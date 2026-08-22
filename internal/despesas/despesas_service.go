package despesas

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrUsuarioObrigatorio     = errors.New("usuário obrigatório")
	ErrDescricaoObrigatoria   = errors.New("descrição obrigatória")
	ErrCategoriaObrigatoria   = errors.New("categoria obrigatória")
	ErrValorInvalido          = errors.New("valor deve ser maior que zero")
	ErrTelegramUserIDInvalido = errors.New("telegramUserId inválido")
	ErrMesInvalido            = errors.New("mês inválido")
	ErrAnoInvalido            = errors.New("ano inválido")
)

type Service struct {
	client *FinTrackClient
}

func NewService(client *FinTrackClient) *Service {
	return &Service{
		client: client,
	}
}

func (s *Service) CriarDespesa(
	request CriarDespesaRequest,
) (*DespesaResponse, error) {

	if request.Usuario.TelegramUserID <= 0 {
		return nil, ErrUsuarioObrigatorio
	}

	request.Usuario.Nome = strings.TrimSpace(
		request.Usuario.Nome,
	)

	request.Usuario.Username = strings.TrimSpace(
		request.Usuario.Username,
	)

	request.Despesa.Descricao = strings.TrimSpace(
		request.Despesa.Descricao,
	)

	request.Despesa.Categoria = strings.TrimSpace(
		request.Despesa.Categoria,
	)

	if request.Despesa.Descricao == "" {
		return nil, ErrDescricaoObrigatoria
	}

	if request.Despesa.Categoria == "" {
		return nil, ErrCategoriaObrigatoria
	}

	if request.Despesa.Valor <= 0 {
		return nil, ErrValorInvalido
	}

	if request.Despesa.DataDespesa == "" {
		request.Despesa.DataDespesa = time.Now().
			UTC().
			Format("2006-01-02T00:00:00Z")
	}

	apiRequest := CriarDespesaAPIRequest{
		Usuario: request.Usuario,
		Despesa: request.Despesa,
	}

	return s.client.CriarDespesa(apiRequest)
}

func (s *Service) BuscarResumoMensal(
	telegramUserID int64,
	mes int,
	ano int,
) (*ResumoMensalResponse, error) {

	if telegramUserID <= 0 {
		return nil, ErrTelegramUserIDInvalido
	}

	if mes < 1 || mes > 12 {
		return nil, ErrMesInvalido
	}

	if ano <= 0 {
		return nil, ErrAnoInvalido
	}

	return s.client.BuscarResumoMensal(
		telegramUserID,
		mes,
		ano,
	)
}
