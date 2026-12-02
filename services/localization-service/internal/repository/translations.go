package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/localization-service/internal/localizationdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func (r *LocalizationRepository) CreateTranslation(ctx context.Context, scope []uuid.UUID, arg localizationdb.CreateTranslationParams, corr uuid.UUID) (localizationdb.CreateTranslationRow, error) {
	var out localizationdb.CreateTranslationRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetLanguageByCode(ctx, arg.LanguageCode); errors.Is(e, pgx.ErrNoRows) {
			return httpx.Unprocessable("UNKNOWN_LANGUAGE", "language code is not configured")
		} else if e != nil {
			return e
		}
		var e error
		if out, e = q.CreateTranslation(ctx, arg); e != nil {
			return e
		}
		return emit(ctx, q, "Translation", "localization.bundle.updated", out.ID, arg.OrganizationID, corr,
			map[string]any{"languageCode": arg.LanguageCode, "resourceKey": arg.ResourceKey})
	})
	if err != nil {
		return out, httpx.MapDBError(err, "translation key already exists for this language")
	}
	return out, nil
}

func (r *LocalizationRepository) GetTranslation(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (localizationdb.LocTranslation, error) {
	var out localizationdb.LocTranslation
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetTranslation(ctx, id)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("translation not found")
		}
		return e
	})
	return out, err
}

func (r *LocalizationRepository) ListTranslations(ctx context.Context, scope []uuid.UUID, lang, module *string, limit, offset int32) ([]localizationdb.LocTranslation, int64, error) {
	var rows []localizationdb.LocTranslation
	var total int64
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if total, e = q.CountTranslations(ctx, localizationdb.CountTranslationsParams{LanguageCode: lang, Module: module}); e != nil {
			return e
		}
		rows, e = q.ListTranslations(ctx, localizationdb.ListTranslationsParams{LanguageCode: lang, Module: module, Limit: limit, Offset: offset})
		return e
	})
	return rows, total, err
}

func (r *LocalizationRepository) UpdateTranslation(ctx context.Context, scope []uuid.UUID, arg localizationdb.UpdateTranslationParams, corr uuid.UUID) (int32, error) {
	var ver int32
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetTranslation(ctx, arg.ID)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("translation not found")
		}
		if e != nil {
			return e
		}
		if cur.OrganizationID == systemOrgID {
			return httpx.Forbidden("system translation cannot be modified")
		}
		ver, e = q.UpdateTranslation(ctx, arg)
		if errors.Is(e, pgx.ErrNoRows) {
			return stale("translation")
		}
		if e != nil {
			return e
		}
		return emit(ctx, q, "Translation", "localization.bundle.updated", arg.ID, scope[0], corr, map[string]any{})
	})
	if err != nil {
		return 0, httpx.MapDBError(err, "")
	}
	return ver, nil
}

func (r *LocalizationRepository) DeleteTranslation(ctx context.Context, scope []uuid.UUID, arg localizationdb.DeleteTranslationParams, corr uuid.UUID) error {
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetTranslation(ctx, arg.ID)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("translation not found")
		}
		if e != nil {
			return e
		}
		if cur.OrganizationID == systemOrgID {
			return httpx.Forbidden("system translation cannot be deleted")
		}
		n, e := q.DeleteTranslation(ctx, arg)
		if e != nil {
			return e
		}
		if n == 0 {
			return stale("translation")
		}
		return emit(ctx, q, "Translation", "localization.bundle.updated", arg.ID, scope[0], corr, map[string]any{"deleted": true})
	})
	if err != nil {
		return httpx.MapDBError(err, "")
	}
	return nil
}

// GetBundle returns key→value for languageCode, overlaid on the fallback
// language bundle (org entries override global; requested language overrides fallback).
func (r *LocalizationRepository) GetBundle(ctx context.Context, scope []uuid.UUID, languageCode string) (map[string]string, error) {
	out := map[string]string{}
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetLanguageByCode(ctx, languageCode); errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("language not found")
		} else if e != nil {
			return e
		}
		if fb, e := q.GetFallbackLanguage(ctx); e == nil && fb.Code != languageCode {
			rows, e := q.ListTranslationsByLanguage(ctx, fb.Code)
			if e != nil {
				return e
			}
			for _, row := range rows {
				out[row.ResourceKey] = row.ResourceValue
			}
		} else if e != nil && !errors.Is(e, pgx.ErrNoRows) {
			return e
		}
		rows, e := q.ListTranslationsByLanguage(ctx, languageCode)
		if e != nil {
			return e
		}
		for _, row := range rows {
			out[row.ResourceKey] = row.ResourceValue
		}
		return nil
	})
	return out, err
}
