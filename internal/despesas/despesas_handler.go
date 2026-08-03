package despesas

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service *Service
}

// NewHandler cria um novo Handler para lidar com requisições HTTP relacionadas a despesas.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// CriarDespesa lida com a criação de uma nova despesa.
func (h *Handler) CriarDespesa(c *fiber.Ctx) error {
	var request CriarDespesaRequest

	if err := c.BodyParser(&request); err != nil {
		log.Println("Erro ao interpretar body:", err)

		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"erro": "body inválido",
		})
	}

	log.Printf(
		"Recebendo despesa: descrição=%s categoria=%s valor=%.2f",
		request.Descricao,
		request.Categoria,
		request.Valor,
	)

	despesaCriada, err := h.service.CriarDespesa(request)
	if err != nil {
		log.Println("Erro ao criar despesa:", err)

		switch {
		case errors.Is(err, ErrDescricaoObrigatoria),
			errors.Is(err, ErrCategoriaObrigatoria),
			errors.Is(err, ErrValorInvalido):

			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"erro": err.Error(),
			})

		default:
			return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
				"erro": "erro ao comunicar com a API FinTrack",
			})
		}
	}

	return c.Status(fiber.StatusCreated).JSON(despesaCriada)
}
