package service

import (
	"context"

	"github.com/bd878/gallery/server/internal/di"
	"github.com/bd878/gallery/server/internal/postgres"
)

type translationsControllerTx struct {
	container di.Container
	TranslationsController
}

func NewTranslationsControllerTx(container di.Container, controller TranslationsController) translationsControllerTx {
	return translationsControllerTx{
		container:              container,
		TranslationsController: controller,
	}
}

func (s translationsControllerTx) SaveTranslation(ctx context.Context, userID, messageID int64, lang, title, text string) error {
	return postgres.WithTx(ctx, s.container, "save translation", func(ctx context.Context) error {
		return s.TranslationsController.SaveTranslation(ctx, userID, messageID, lang, title, text)
	})
}

func (s translationsControllerTx) UpdateTranslation(ctx context.Context, messageID int64, lang string, title, text *string) error {
	return postgres.WithTx(ctx, s.container, "update translation", func(ctx context.Context) error {
		return s.TranslationsController.UpdateTranslation(ctx, messageID, lang, title, text)
	})
}

func (s translationsControllerTx) DeleteTranslation(ctx context.Context, messageID int64, lang string) error {
	return postgres.WithTx(ctx, s.container, "delete translation", func(ctx context.Context) error {
		return s.TranslationsController.DeleteTranslation(ctx, messageID, lang)
	})
}
