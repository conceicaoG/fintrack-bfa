package despesas

import (
	"errors"
	"log"
	"strconv"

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

func (h *Handler) BuscarResumoMensal(c *fiber.Ctx) error {
	telegramUserID, err := strconv.ParseInt(
		c.Query("telegramUserId"),
		10,
		64,
	)
	if err != nil || telegramUserID <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"erro": "telegramUserId inválido",
		})
	}

	mes, err := strconv.Atoi(c.Query("mes"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"erro": "mês inválido",
		})
	}

	ano, err := strconv.Atoi(c.Query("ano"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"erro": "ano inválido",
		})
	}

	resumo, err := h.service.BuscarResumoMensal(
		telegramUserID,
		mes,
		ano,
	)
	if err != nil {
		switch {
		case errors.Is(err, ErrTelegramUserIDInvalido),
			errors.Is(err, ErrMesInvalido),
			errors.Is(err, ErrAnoInvalido):

			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"erro": err.Error(),
			})

		default:
			log.Printf(
				"[BFA] Erro ao buscar resumo mensal: %v",
				err,
			)

			return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
				"erro": "erro ao consultar resumo na API FinTrack",
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(resumo)
}
