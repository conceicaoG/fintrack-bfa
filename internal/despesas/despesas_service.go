package despesas

import (
	"errors"
	"strings"
	"time"
)

// Erros de validação para criação de despesas.
var (
	ErrDescricaoObrigatoria = errors.New("descrição obrigatória")
	ErrCategoriaObrigatoria = errors.New("categoria obrigatória")
	ErrValorInvalido        = errors.New("valor deve ser maior que zero")
)

type Service struct {
	client *FinTrackClient
}

// NewService cria um novo serviço para lidar com operações relacionadas a despesas.
func NewService(client *FinTrackClient) *Service {
	return &Service{
		client: client,
	}
}

// CriarDespesa valida os dados da despesa e envia a requisição para a API FinTrack.
func (s *Service) CriarDespesa(
	request CriarDespesaRequest,
) (*DespesaResponse, error) {
	request.Descricao = strings.TrimSpace(request.Descricao)
	request.Categoria = strings.TrimSpace(request.Categoria)

	if request.Descricao == "" {
		return nil, ErrDescricaoObrigatoria
	}

	if request.Categoria == "" {
		return nil, ErrCategoriaObrigatoria
	}

	if request.Valor <= 0 {
		return nil, ErrValorInvalido
	}

	dataDespesa := request.DataDespesa

	if dataDespesa == "" {
		dataDespesa = time.Now().
			UTC().
			Format("2006-01-02T00:00:00Z")
	}

	apiRequest := CriarDespesaAPIRequest{
		Descricao:   request.Descricao,
		Valor:       request.Valor,
		Categoria:   request.Categoria,
		DataDespesa: dataDespesa,
	}

	return s.client.CriarDespesa(apiRequest)
}
