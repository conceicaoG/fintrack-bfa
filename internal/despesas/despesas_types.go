package despesas

// CriarDespesaRequest representa a estrutura de dados para criar uma nova despesa.
type CriarDespesaRequest struct {
	Descricao   string  `json:"descricao"`
	Valor       float64 `json:"valor"`
	Categoria   string  `json:"categoria"`
	DataDespesa string  `json:"dataDespesa,omitempty"`
}

// CriarDespesaAPIRequest representa a estrutura de dados enviada para a API FinTrack ao criar uma nova despesa.
type CriarDespesaAPIRequest struct {
	Descricao   string  `json:"descricao"`
	Valor       float64 `json:"valor"`
	Categoria   string  `json:"categoria"`
	DataDespesa string  `json:"dataDespesa"`
}

// DespesaResponse representa a estrutura de dados retornada pela API FinTrack ao criar uma nova despesa.
type DespesaResponse struct {
	ID          int     `json:"id"`
	Descricao   string  `json:"descricao"`
	Valor       float64 `json:"valor"`
	Categoria   string  `json:"categoria"`
	DataDespesa string  `json:"dataDespesa"`
}
