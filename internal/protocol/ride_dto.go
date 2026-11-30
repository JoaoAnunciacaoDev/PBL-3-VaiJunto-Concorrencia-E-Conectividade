package protocol

import (
	"time"

	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/enum"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/models"
	"github.com/google/uuid"
)

type CreateRideRequest struct {
	DepartureAt time.Time            `json:"departure_at"`
	Segments    []CreateStageRequest `json:"segments"`
}

type CreateStageRequest struct {
	Origin         enum.City `json:"origin"`
	Destination    enum.City `json:"destination"`
	DepartureAt    time.Time `json:"departure_at"`
	ArrivalAt      time.Time `json:"arrival_at"`
	PriceCents     int       `json:"price_cents"`
	AvailableSeats int       `json:"available_seats"`
}

type CancelRideRequest struct {
	RideID    uuid.UUID `json:"ride_id"`
	SignedTxs []string  `json:"signed_txs,omitempty"`
}

type StartRideRequest struct {
	RideID uuid.UUID `json:"ride_id"`
}

type FinishRideRequest struct {
	RideID    uuid.UUID `json:"ride_id"`
	SignedTxs []string  `json:"signed_txs,omitempty"`
}

type FinishSegmentRequest struct {
	RideID    uuid.UUID `json:"ride_id"`
	SegmentID uuid.UUID `json:"segment_id"`
	SignedTxs []string  `json:"signed_txs,omitempty"`
}

type ReportNoShowRequest struct {
	RideID        uuid.UUID `json:"ride_id"`
	ReservationID uuid.UUID `json:"reservation_id"`
	PassengerID   uuid.UUID `json:"passenger_id"`
	Comment       string    `json:"comment"`
	SignedTx      string    `json:"signed_tx,omitempty"`
}

type GetRidePassengersRequest struct {
	RideID uuid.UUID `json:"ride_id"`
}

// RidePassengersResponse organiza os passageiros confirmados por trecho da
// carona. Apenas dados públicos do passageiro são enviados ao motorista.
type RidePassengersResponse struct {
	RideID   uuid.UUID                       `json:"ride_id"`
	Segments []RideSegmentPassengersResponse `json:"segments"`
}

type RideSegmentPassengersResponse struct {
	SegmentID   uuid.UUID      `json:"segment_id"`
	Origin      enum.City      `json:"origin"`
	Destination enum.City      `json:"destination"`
	DepartureAt time.Time      `json:"departure_at"`
	ArrivalAt   time.Time      `json:"arrival_at"`
	Passengers  []UserResponse `json:"passengers"`
}

type SearchItinerariesRequest struct {
	Origin      enum.City `json:"origin"`
	Destination enum.City `json:"destination"`
	Date        time.Time `json:"date"`
}

type ItineraryResponse struct {
	Segments        []ItinerarySegmentResponse `json:"segments"`
	DepartureAt     time.Time                  `json:"departure_at"`
	ArrivalAt       time.Time                  `json:"arrival_at"`
	TotalPriceCents int                        `json:"total_price_cents"`
}

type ItinerarySegmentResponse struct {
	RideID            uuid.UUID `json:"ride_id"`
	SegmentID         uuid.UUID `json:"segment_id"`
	CompanyID         string    `json:"company_id"`
	DriverID          uuid.UUID `json:"driver_id,omitempty"`
	DriverName        string    `json:"driver_name,omitempty"`
	DriverWallet      string    `json:"driver_wallet,omitempty"`
	DriverRating      float64   `json:"driver_rating,omitempty"`
	DriverRatingCount int       `json:"driver_rating_count,omitempty"`
	Origin            enum.City `json:"origin"`
	Destination       enum.City `json:"destination"`
	DepartureAt       time.Time `json:"departure_at"`
	ArrivalAt         time.Time `json:"arrival_at"`
	PriceCents        int       `json:"price_cents"`
	AvailableSeats    int       `json:"available_seats"`
}

type ConfirmReservationRequest struct {
	ReservationID uuid.UUID                `json:"reservation_id,omitempty"`
	Segments      []models.ReservedSegment `json:"segments"`
	SignedTx      string                   `json:"signed_tx,omitempty"`
}

type CancelReservationRequest struct {
	ReservationID uuid.UUID `json:"reservation_id"`
	SignedTx      string    `json:"signed_tx,omitempty"`
}
