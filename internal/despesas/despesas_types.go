package despesas

// UsuarioRequest representa os dados do usuário vindos do Telegram.
type UsuarioRequest struct {
	TelegramUserID int64  `json:"telegramUserId"`
	Nome           string `json:"nome"`
	Username       string `json:"username"`
}

// DespesaRequest representa os dados da despesa.
type DespesaRequest struct {
	Descricao   string  `json:"descricao"`
	Valor       float64 `json:"valor"`
	Categoria   string  `json:"categoria"`
	DataDespesa string  `json:"dataDespesa,omitempty"`
}

// CriarDespesaRequest representa o request recebido pelo BFA.
type CriarDespesaRequest struct {
	Usuario UsuarioRequest `json:"usuario"`
	Despesa DespesaRequest `json:"despesa"`
}

// CriarDespesaAPIRequest representa o request enviado pelo BFA para a API.
type CriarDespesaAPIRequest struct {
	Usuario UsuarioRequest `json:"usuario"`
	Despesa DespesaRequest `json:"despesa"`
}

// DespesaResponse representa a despesa retornada pela API.
type DespesaResponse struct {
	ID          int     `json:"id"`
	Descricao   string  `json:"descricao"`
	Valor       float64 `json:"valor"`
	Categoria   string  `json:"categoria"`
	DataDespesa string  `json:"dataDespesa"`
	UsuarioID   int64   `json:"usuarioId"`
}

type ResumoMensalResponse struct {
	Mes      int               `json:"mes"`
	Ano      int               `json:"ano"`
	Total    float64           `json:"total"`
	Despesas []DespesaResponse `json:"despesas"`
}
