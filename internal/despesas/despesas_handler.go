package despesas

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) CriarDespesa(c *fiber.Ctx) error {
	var request CriarDespesaRequest

	if err := c.BodyParser(&request); err != nil {
		log.Println("[BFA] Erro ao interpretar body:", err)

		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"erro": "body inválido",
		})
	}

	log.Printf(
		"[BFA] Recebendo despesa | telegramUserId=%d | descricao=%s | categoria=%s | valor=%.2f",
		request.Usuario.TelegramUserID,
		request.Despesa.Descricao,
		request.Despesa.Categoria,
		request.Despesa.Valor,
	)

	despesaCriada, err := h.service.CriarDespesa(request)
	if err != nil {
		log.Println("[BFA] Erro ao criar despesa:", err)

		switch {
		case errors.Is(err, ErrUsuarioObrigatorio),
			errors.Is(err, ErrDescricaoObrigatoria),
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
