package client

import (
	"bufio"
	"encoding/json"
	"fmt"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/enum"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/models"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/protocol"
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/utils"
	"io"
)

func authenticatedMenu(tcpClient *TCPClient, input *bufio.Reader, output io.Writer, user protocol.UserResponse) enum.MenuResult {
	for {
		companyHeader := ""
		if user.CompanyID != "" {
			companyHeader = fmt.Sprintf(" [%s]", user.CompanyID)
		}
		fmt.Fprintf(output, "\n=== Área de %s%s ===\n", user.Name, companyHeader)
		if tcpClient.Wallet != nil {
			if info, enabled, err := fetchChainInfo(tcpClient, tcpClient.Wallet.Address.Hex()); err == nil && enabled {
				fmt.Fprintf(output, "Saldo VJT: %s\n", formatCents(int(info.BalanceCents)))
			}
		}
		fmt.Fprintln(output, "1 - Ver meu perfil")
		fmt.Fprintln(output, "2 - Opções de passageiro")

		if user.Role == models.RoleDriver {
			fmt.Fprintln(output, "3 - Opções de motorista")
		}

		fmt.Fprintln(output, "0 - Logout")

		choice, err := readLine(input, output, "Opção: ")
		if err != nil {
			return enum.MenuBack
		}

		switch choice {
		case "1":
			utils.ClearTerminal()
			if !showMyProfile(tcpClient, output) {
				return enum.MenuDisconnected
			}
			if !waitForEnter(input, output) {
				return enum.MenuBack
			}
			utils.ClearTerminal()

		case "2":
			utils.ClearTerminal()
			if passengerMenu(tcpClient, input, output) == enum.MenuDisconnected {
				return enum.MenuDisconnected
			}

		case "3":
			if user.Role != models.RoleDriver {
				utils.ClearTerminal()
				fmt.Fprintln(output, "Opção inválida.")
				continue
			}

			utils.ClearTerminal()
			if driverMenu(tcpClient, input, output) == enum.MenuDisconnected {
				return enum.MenuDisconnected
			}

		case "0":
			utils.ClearTerminal()
			if !logout(tcpClient, output) {
				return enum.MenuDisconnected
			}
			return enum.MenuBack

		default:
			utils.ClearTerminal()
			fmt.Fprintln(output, "Opção inválida.")
		}
	}
}

// showMyProfile solicita ao servidor as informações do perfil do usuário autenticado e as exibe no terminal.
// Retorna um booleano indicando se a conexão com o servidor foi mantida.
func showMyProfile(tcpClient *TCPClient, output io.Writer) bool {
	response, err := tcpClient.Send(protocol.Request{Action: "get_my_profile"})
	if err != nil {
		fmt.Fprintf(output, "Erro de comunicação: %v\n", err)
		return false
	}
	if response.Success != "success" {
		fmt.Fprintln(output, response.Message)
		return true
	}

	var user protocol.UserResponse
	if err := json.Unmarshal(response.Payload, &user); err != nil {
		fmt.Fprintln(output, "O servidor retornou uma resposta inválida.")
		return true
	}

	profile := "Passageiro"
	if user.Role == models.RoleDriver {
		profile = "Motorista"
	}
	company := user.CompanyID
	if company == "" {
		company = "Não informada"
	}
	fmt.Fprintf(output, "Nome: %s\nE-mail: %s\n", user.Name, user.Email)
	if user.CPF != "" {
		fmt.Fprintf(output, "CPF: %s\n", user.CPF)
	}
	fmt.Fprintf(output, "Perfil: %s\nEmpresa: %s\n", profile, company)
	if rep, ok := fetchMyReputationSilent(tcpClient, user.WalletAddress); ok {
		fmt.Fprintf(output, "Nota média: %s\n", formatAverageScore(rep.AverageScore, rep.TotalRatings))
	} else {
		fmt.Fprintf(output, "Nota média: 5.00 / 5.00 (sem avaliações ainda)\n")
	}
	if user.WalletAddress != "" {
		if info, enabled, cErr := fetchChainInfo(tcpClient, user.WalletAddress); cErr == nil && enabled {
			fmt.Fprintf(output, "Saldo VJT: %s\n", formatCents(int(info.BalanceCents)))
		}
	}
	return true
}

func fetchMyReputationSilent(tcpClient *TCPClient, walletAddr string) (*models.UserReputation, bool) {
	payload, _ := json.Marshal(protocol.GetUserReputationRequest{WalletAddress: walletAddr})
	resp, err := tcpClient.Send(protocol.Request{
		Action:  protocol.ActionGetUserReputation,
		Payload: payload,
	})
	if err != nil || resp.Success != "success" {
		return nil, false
	}
	var rep models.UserReputation
	if err := json.Unmarshal(resp.Payload, &rep); err != nil {
		return nil, false
	}
	return &rep, true
}

// logout envia uma solicitação de logout ao servidor e exibe a mensagem de resposta no terminal.
// Retorna um booleano indicando se a conexão com o servidor foi mantida.
func logout(tcpClient *TCPClient, output io.Writer) bool {
	response, err := tcpClient.Send(protocol.Request{Action: "logout"})
	if err != nil {
		fmt.Fprintf(output, "Erro de comunicação: %v\n", err)
		return false
	}

	fmt.Fprintln(output, response.Message)
	return true
}
