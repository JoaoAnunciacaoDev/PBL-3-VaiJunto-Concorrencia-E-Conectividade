package consortium

import (
	"bytes"
	"strings"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/models"
	"github.com/google/uuid"
)

// CoordinatorRepo é a interface do repositório local necessária para o Coordenador 2PC.
type CoordinatorRepo interface {
	GetRideByID(id uuid.UUID) (*models.Ride, error)
	DecrementSeat(rideID, segmentID uuid.UUID) error
	IncrementSeat(rideID, segmentID uuid.UUID) error
	DecrementSeatIdempotent(rideID, segmentID uuid.UUID, txID string) error
	IsTxApplied(txID string, segmentID uuid.UUID) bool
}

// Coordinator orquestra a confirmação de itinerários multitrecho via Two-Phase Commit (2PC).
type Coordinator struct {
	companyID   string
	clock       *LamportClock
	peers       *PeerRegistry
	wal         *WAL
	lockStore   *LockStore
	repo        CoordinatorRepo
	httpClient  *http.Client
	httpTimeout time.Duration
}

// NewCoordinator instancia um novo coordenador de transações distribuídas.
func NewCoordinator(
	companyID string,
	clock *LamportClock,
	peers *PeerRegistry,
	wal *WAL,
	lockStore *LockStore,
	repo CoordinatorRepo,
	httpTimeout time.Duration,
) *Coordinator {
	if httpTimeout <= 0 {
		httpTimeout = 3 * time.Second
	}

	return &Coordinator{
		companyID:   companyID,
		clock:       clock,
		peers:       peers,
		wal:         wal,
		lockStore:   lockStore,
		repo:        repo,
		httpClient:  &http.Client{Timeout: httpTimeout},
		httpTimeout: httpTimeout,
	}
}

type prepareResult struct {
	segment models.ReservedSegment
	ok      bool
	reason  string
}

// PassengerBookingInfo carrega a identificação da reserva e do passageiro que origina o 2PC,
// permitindo que empresas participantes registrem quem reservou seus trechos.
type PassengerBookingInfo struct {
	ReservationID   uuid.UUID
	PassengerID     uuid.UUID
	PassengerName   string
	PassengerEmail  string
	PassengerWallet string
}

// ConfirmItinerary executa o Two-Phase Commit atômico para reservar todos os trechos do itinerário.
func (c *Coordinator) ConfirmItinerary(passengerID uuid.UUID, segments []models.ReservedSegment) error {
	return c.ConfirmItineraryWithHook(PassengerBookingInfo{PassengerID: passengerID}, segments, nil)
}

func (c *Coordinator) ConfirmItineraryWithPassenger(info PassengerBookingInfo, segments []models.ReservedSegment) error {
	return c.ConfirmItineraryWithHook(info, segments, nil)
}

// ConfirmItineraryWithHook executa o 2PC e aciona beforeCommit (ex.: liquidação on-chain) entre PREPARE e COMMIT.
func (c *Coordinator) ConfirmItineraryWithHook(info PassengerBookingInfo, segments []models.ReservedSegment, beforeCommit func() error) error {
	if len(segments) == 0 {
		return errors.New("itinerário sem trechos")
	}

	txID := uuid.New().String()
	lamport := c.clock.Tick()

	segmentIDStrings := make([]string, 0, len(segments))
	walSegments := make([]WALSegment, 0, len(segments))
	for i, s := range segments {
		segmentIDStrings = append(segmentIDStrings, s.SegmentID.String())
		walSegments = append(walSegments, WALSegment{
			SegmentID:    s.SegmentID,
			RideID:       s.RideID,
			CompanyID:    s.CompanyID,
			SegmentIndex: i,
		})
	}

	log.Printf("[coordinator] iniciando 2PC tx_id=%s trechos=%d lamport=%d", txID, len(segments), lamport)

	if err := c.wal.Append(WALEntry{
		TxID:            txID,
		Role:            "coordinator",
		Status:          TxPrepared,
		CoordinatorID:   c.companyID,
		SegmentIDs:      segmentIDStrings,
		Segments:        walSegments,
		ReservationID:   info.ReservationID,
		PassengerID:     info.PassengerID,
		PassengerName:   info.PassengerName,
		PassengerEmail:  info.PassengerEmail,
		PassengerWallet: info.PassengerWallet,
		UpdatedAt:       time.Now(),
	}); err != nil {
		return fmt.Errorf("falha ao persistir início da transação no WAL: %w", err)
	}

	// FASE 1: PREPARE
	var preparedSegments []models.ReservedSegment
	var prepareError error

	for idx, segment := range segments {
		log.Printf(
			"[2pc] tx_id=%s role=coordinator stage=PREPARE_SEND participant=%s segment_id=%s",
			txID, segment.CompanyID, segment.SegmentID,
		)

		res := c.prepareSegment(txID, lamport, info, idx, segment)

		if !res.ok {
			log.Printf(
				"[2pc] tx_id=%s role=coordinator stage=PREPARE_RESULT participant=%s result=REJECTED reason=%s",
				txID, segment.CompanyID, res.reason,
			)

			prepareError = fmt.Errorf(
				"trecho da empresa %s indisponível: %s",
				segment.CompanyID, res.reason,
			)
			break
		}

		log.Printf(
			"[2pc] tx_id=%s role=coordinator stage=PREPARE_RESULT participant=%s result=PREPARED",
			txID, segment.CompanyID,
		)

		preparedSegments = append(preparedSegments, segment)
	}

	if prepareError != nil {
		log.Printf("[coordinator] falha no PREPARE da tx_id=%s: %v. Abortando trechos preparados...", txID, prepareError)
		c.abortPreparedSegments(txID, preparedSegments)

		_ = c.wal.Append(WALEntry{
			TxID:            txID,
			Role:            "coordinator",
			Status:          TxAborted,
			CoordinatorID:   c.companyID,
			SegmentIDs:      segmentIDStrings,
			Segments:        walSegments,
			ReservationID:   info.ReservationID,
			PassengerID:     info.PassengerID,
			PassengerName:   info.PassengerName,
			PassengerEmail:  info.PassengerEmail,
			PassengerWallet: info.PassengerWallet,
			UpdatedAt:       time.Now(),
		})

		return prepareError
	}

	if beforeCommit != nil {
		if err := beforeCommit(); err != nil {
			log.Printf("[coordinator] hook pré-commit falhou para tx_id=%s: %v. Abortando trechos preparados...", txID, err)
			c.abortPreparedSegments(txID, preparedSegments)
			_ = c.wal.Append(WALEntry{
				TxID:            txID,
				Role:            "coordinator",
				Status:          TxAborted,
				CoordinatorID:   c.companyID,
				SegmentIDs:      segmentIDStrings,
				Segments:        walSegments,
				ReservationID:   info.ReservationID,
				PassengerID:     info.PassengerID,
				PassengerName:   info.PassengerName,
				PassengerEmail:  info.PassengerEmail,
				PassengerWallet: info.PassengerWallet,
				UpdatedAt:       time.Now(),
			})
			return err
		}
	}

	// DECISÃO DE COMMIT (Ponto de Não-Retorno)
	if err := c.wal.Append(WALEntry{
		TxID:            txID,
		Role:            "coordinator",
		Status:          TxCommitted,
		CoordinatorID:   c.companyID,
		SegmentIDs:      segmentIDStrings,
		Segments:        walSegments,
		ReservationID:   info.ReservationID,
		PassengerID:     info.PassengerID,
		PassengerName:   info.PassengerName,
		PassengerEmail:  info.PassengerEmail,
		PassengerWallet: info.PassengerWallet,
		UpdatedAt:       time.Now(),
	}); err != nil {
		c.abortPreparedSegments(txID, preparedSegments)
		return fmt.Errorf("falha ao persistir decisão de commit no WAL: %w", err)
	}

	log.Printf("[coordinator] decisão COMMIT confirmada no WAL para tx_id=%s. Efetivando assentos...", txID)

	// FASE 2: COMMIT
	var commitErr error
	for idx, segment := range segments {
		log.Printf(
			"[2pc] tx_id=%s role=coordinator stage=COMMIT_SEND participant=%s segment_id=%s",
			txID, segment.CompanyID, segment.SegmentID,
		)

		if err := c.commitSegment(txID, info, idx, segment); err != nil {
			log.Printf(
				"[2pc] tx_id=%s role=coordinator stage=COMMIT_RESULT participant=%s result=ERROR error=%v",
				txID, segment.CompanyID, err,
			)
			commitErr = err
			break
		}

		log.Printf(
			"[2pc] tx_id=%s role=coordinator stage=COMMIT_RESULT participant=%s result=SUCCESS",
			txID, segment.CompanyID,
		)
	}

	if commitErr != nil {
		log.Printf("[coordinator] falha ao comitar itinerário via 2PC tx_id=%s: %v", txID, commitErr)
		return commitErr
	}

	log.Printf("[coordinator] itinerário confirmado com sucesso via 2PC tx_id=%s", txID)
	return nil
}

func (c *Coordinator) prepareSegment(txID string, lamport uint64, info PassengerBookingInfo, segmentIndex int, segment models.ReservedSegment) prepareResult {
	if segment.CompanyID == c.companyID {
		// Trecho sob responsabilidade desta própria empresa
		ride, err := c.repo.GetRideByID(segment.RideID)
		if err != nil || !ride.CanBook() {
			return prepareResult{segment: segment, ok: false, reason: "carona local indisponível"}
		}

		available := 0
		found := false
		for _, st := range ride.Segments {
			if st.ID == segment.SegmentID {
				if st.GetStatus() == models.StageStatusCompleted {
					return prepareResult{segment: segment, ok: false, reason: "trecho local já foi concluído"}
				}
				available = st.AvailableSeats
				found = true
				break
			}
		}

		if !found || available <= 0 {
			return prepareResult{segment: segment, ok: false, reason: "sem assentos disponíveis no trecho local"}
		}

		lock := SegmentLock{
			TxID:          txID,
			CoordinatorID: c.companyID,
			LamportClock:  lamport,
		}

		acquired, _, err := c.lockStore.TryAcquire(segment.SegmentID.String(), lock)
		if err != nil || !acquired {
			return prepareResult{segment: segment, ok: false, reason: "conflito de lock concorrente no trecho local"}
		}

		// Marca lock como preparado localmente
		c.lockStore.MarkPrepared(segment.SegmentID.String(), txID)

		return prepareResult{segment: segment, ok: true}
	}

	// Trecho sob responsabilidade de um peer remoto
	peer, exists := c.peers.Get(segment.CompanyID)
	if !exists {
		return prepareResult{segment: segment, ok: false, reason: "empresa parceira não registrada no consórcio"}
	}

	bodyPayload := map[string]any{
		"tx_id":                  txID,
		"coordinator_company_id": c.companyID,
		"lamport_clock":          lamport,
		"passenger_id":           info.PassengerID,
		"ride_id":                segment.RideID,
		"segment_index":          segmentIndex,
	}
	if info.ReservationID != uuid.Nil {
		bodyPayload["reservation_id"] = info.ReservationID
	}
	if info.PassengerName != "" {
		bodyPayload["passenger_name"] = info.PassengerName
	}
	if info.PassengerEmail != "" {
		bodyPayload["passenger_email"] = info.PassengerEmail
	}
	if info.PassengerWallet != "" {
		bodyPayload["passenger_wallet"] = info.PassengerWallet
	}
	reqBody, _ := json.Marshal(bodyPayload)

	url := fmt.Sprintf("%s/internal/v1/segments/%s/prepare", peer.InternalURL, segment.SegmentID)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, url, bytes.NewReader(reqBody))
	if err != nil {
		return prepareResult{segment: segment, ok: false, reason: err.Error()}
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Printf("[coordinator] falha de comunicação com empresa %s no trecho %s: %v", segment.CompanyID, segment.SegmentID, err)
		errStr := err.Error()
		if strings.Contains(errStr, "Client.Timeout") || strings.Contains(errStr, "context deadline exceeded") {
			return prepareResult{segment: segment, ok: false, reason: "servidor da empresa não respondeu a tempo (timeout)"}
		}
		if strings.Contains(errStr, "connection refused") || strings.Contains(errStr, "connectex") {
			return prepareResult{segment: segment, ok: false, reason: "servidor da empresa está fora do ar (conexão recusada)"}
		}
		return prepareResult{segment: segment, ok: false, reason: "servidor da empresa temporariamente inacessível"}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errData struct {
			Reason string `json:"reason"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&errData)
		reason := errData.Reason
		if reason == "" {
			reason = fmt.Sprintf("status HTTP %d", resp.StatusCode)
		}
		return prepareResult{segment: segment, ok: false, reason: reason}
	}

	var resData struct {
		OK           bool   `json:"ok"`
		LamportClock uint64 `json:"lamport_clock"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&resData); err != nil {
		return prepareResult{segment: segment, ok: false, reason: "resposta JSON inválida do peer"}
	}

	c.clock.Update(resData.LamportClock)
	return prepareResult{segment: segment, ok: resData.OK}
}

func (c *Coordinator) abortPreparedSegments(txID string, segments []models.ReservedSegment) {
	for _, segment := range segments {
		if segment.CompanyID == c.companyID {
			c.lockStore.Release(segment.SegmentID.String(), txID)
			continue
		}

		peer, exists := c.peers.Get(segment.CompanyID)
		if !exists {
			continue
		}

		reqBody, _ := json.Marshal(map[string]any{
			"tx_id":                  txID,
			"coordinator_company_id": c.companyID,
		})

		url := fmt.Sprintf("%s/internal/v1/segments/%s/abort", peer.InternalURL, segment.SegmentID)
		req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, url, bytes.NewReader(reqBody))
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
			resp, err := c.httpClient.Do(req)
			if err == nil {
				resp.Body.Close()
			}
		}
	}
}

func (c *Coordinator) commitSegment(txID string, info PassengerBookingInfo, segmentIndex int, segment models.ReservedSegment) error {
	if segment.CompanyID == c.companyID {
		if err := c.repo.DecrementSeatIdempotent(segment.RideID, segment.SegmentID, txID); err != nil {
			c.lockStore.Release(segment.SegmentID.String(), txID)
			return err
		}
		c.lockStore.Release(segment.SegmentID.String(), txID)
		return nil
	}

	peer, exists := c.peers.Get(segment.CompanyID)
	if !exists {
		err := fmt.Errorf("peer %s não encontrado para tx_id=%s", segment.CompanyID, txID)
		log.Printf("[coordinator] %v", err)
		return err
	}

	bodyPayload := map[string]any{
		"tx_id":                  txID,
		"coordinator_company_id": c.companyID,
		"ride_id":                segment.RideID,
		"segment_index":          segmentIndex,
	}
	if info.ReservationID != uuid.Nil {
		bodyPayload["reservation_id"] = info.ReservationID
	}
	if info.PassengerID != uuid.Nil {
		bodyPayload["passenger_id"] = info.PassengerID
	}
	if info.PassengerName != "" {
		bodyPayload["passenger_name"] = info.PassengerName
	}
	if info.PassengerEmail != "" {
		bodyPayload["passenger_email"] = info.PassengerEmail
	}
	if info.PassengerWallet != "" {
		bodyPayload["passenger_wallet"] = info.PassengerWallet
	}
	reqBody, _ := json.Marshal(bodyPayload)

	url := fmt.Sprintf("%s/internal/v1/segments/%s/commit", peer.InternalURL, segment.SegmentID)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, url, bytes.NewReader(reqBody))
	if err != nil {
		log.Printf("[coordinator] erro ao montar commit para peer %s: %v", segment.CompanyID, err)
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Printf("[coordinator] falha de comunicação no commit para peer %s (será retransmitido no recovery): %v", segment.CompanyID, err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errData struct {
			Reason string `json:"reason"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&errData)
		reason := errData.Reason
		if reason == "" {
			reason = fmt.Sprintf("status HTTP %d", resp.StatusCode)
		}
		log.Printf("[coordinator] commit retornou erro do peer %s para tx_id=%s: %s", segment.CompanyID, txID, reason)
		return fmt.Errorf("peer %s rejeitou commit: %s", segment.CompanyID, reason)
	}

	return nil
}

// RecoverPendingCommits varre o WAL na inicialização do servidor e retransmite
// confirmações para quaisquer transações decididas com COMMITTED antes de uma eventual queda.
// Cada trecho é enviado exclusivamente à empresa proprietária acompanhado do respectivo ride_id,
// e trechos locais da empresa coordenadora são efetivados diretamente no repositório de forma idempotente.
func (c *Coordinator) RecoverPendingCommits() {
	entries, err := c.wal.ReadAll()
	if err != nil {
		log.Printf("[coordinator] erro ao ler WAL no recovery: %v", err)
		return
	}

	for _, entry := range entries {
		if entry.Role == "coordinator" && entry.Status == TxCommitted {
			log.Printf("[coordinator] recuperando transação COMMITTED pendente tx_id=%s", entry.TxID)

			if len(entry.Segments) > 0 {
				for _, seg := range entry.Segments {
					if seg.CompanyID == c.companyID {
						// 1. Trecho local do coordenador: efetivação no próprio repositório
						if err := c.repo.DecrementSeatIdempotent(seg.RideID, seg.SegmentID, entry.TxID); err != nil {
							log.Printf("[coordinator] recovery trecho local seg=%s tx_id=%s: %v", seg.SegmentID, entry.TxID, err)
						}
						c.lockStore.Release(seg.SegmentID.String(), entry.TxID)
					} else {
						// 2. Trecho remoto: encaminhamento exclusivo ao peer proprietário contendo o ride_id
						peer, exists := c.peers.Get(seg.CompanyID)
						if !exists {
							log.Printf("[coordinator] peer %s não encontrado para recovery seg=%s tx_id=%s", seg.CompanyID, seg.SegmentID, entry.TxID)
							continue
						}

						url := fmt.Sprintf("%s/internal/v1/segments/%s/commit", peer.InternalURL, seg.SegmentID)
						bodyPayload := map[string]any{
							"tx_id":                  entry.TxID,
							"coordinator_company_id": c.companyID,
							"ride_id":                seg.RideID,
							"segment_index":          seg.SegmentIndex,
						}
						if entry.ReservationID != uuid.Nil {
							bodyPayload["reservation_id"] = entry.ReservationID
						}
						if entry.PassengerID != uuid.Nil {
							bodyPayload["passenger_id"] = entry.PassengerID
						}
						if entry.PassengerName != "" {
							bodyPayload["passenger_name"] = entry.PassengerName
						}
						if entry.PassengerEmail != "" {
							bodyPayload["passenger_email"] = entry.PassengerEmail
						}
						if entry.PassengerWallet != "" {
							bodyPayload["passenger_wallet"] = entry.PassengerWallet
						}
						reqBody, _ := json.Marshal(bodyPayload)
						req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(reqBody))
						if err == nil {
							req.Header.Set("Content-Type", "application/json")
							resp, err := c.httpClient.Do(req)
							if err == nil {
								resp.Body.Close()
							} else {
								log.Printf("[coordinator] recovery peer %s falhou na conexão: %v", seg.CompanyID, err)
							}
						}
					}
				}
			}
		}
	}
}
