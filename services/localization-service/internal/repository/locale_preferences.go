package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/localization-service/internal/localizationdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func (r *LocalizationRepository) CreateLocaleFormat(ctx context.Context, scope []uuid.UUID, arg localizationdb.CreateLocaleFormatParams, corr uuid.UUID) (localizationdb.CreateLocaleFormatRow, error) {
	var out localizationdb.CreateLocaleFormatRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if out, e = q.CreateLocaleFormat(ctx, arg); e != nil {
			return e
		}
		return emit(ctx, q, "LocaleFormat", "localization.locale_format.updated", out.ID, arg.OrganizationID, corr,
			map[string]any{"localeCode": arg.LocaleCode})
	})
	if err != nil {
		return out, httpx.MapDBError(err, "locale format already exists in organization")
	}
	return out, nil
}

func (r *LocalizationRepository) GetLocaleFormat(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (localizationdb.LocLocaleFormat, error) {
	var out localizationdb.LocLocaleFormat
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetLocaleFormat(ctx, id)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("locale format not found")
		}
		return e
	})
	return out, err
}

func (r *LocalizationRepository) ListLocaleFormats(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]localizationdb.LocLocaleFormat, int64, error) {
	var rows []localizationdb.LocLocaleFormat
	var total int64
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if total, e = q.CountLocaleFormats(ctx); e != nil {
			return e
		}
		rows, e = q.ListLocaleFormats(ctx, localizationdb.ListLocaleFormatsParams{Limit: limit, Offset: offset})
		return e
	})
	return rows, total, err
}

func (r *LocalizationRepository) UpdateLocaleFormat(ctx context.Context, scope []uuid.UUID, arg localizationdb.UpdateLocaleFormatParams, corr uuid.UUID) (int32, error) {
	var ver int32
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetLocaleFormat(ctx, arg.ID)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("locale format not found")
		}
		if e != nil {
			return e
		}
		if cur.OrganizationID == systemOrgID {
			return httpx.Forbidden("system locale format cannot be modified")
		}
		ver, e = q.UpdateLocaleFormat(ctx, arg)
		if errors.Is(e, pgx.ErrNoRows) {
			return stale("locale format")
		}
		if e != nil {
			return e
		}
		return emit(ctx, q, "LocaleFormat", "localization.locale_format.updated", arg.ID, scope[0], corr, map[string]any{})
	})
	if err != nil {
		return 0, httpx.MapDBError(err, "")
	}
	return ver, nil
}

func (r *LocalizationRepository) DeleteLocaleFormat(ctx context.Context, scope []uuid.UUID, arg localizationdb.DeleteLocaleFormatParams, corr uuid.UUID) error {
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetLocaleFormat(ctx, arg.ID)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("locale format not found")
		}
		if e != nil {
			return e
		}
		if cur.OrganizationID == systemOrgID {
			return httpx.Forbidden("system locale format cannot be deleted")
		}
		n, e := q.DeleteLocaleFormat(ctx, arg)
		if e != nil {
			return e
		}
		if n == 0 {
			return stale("locale format")
		}
		return emit(ctx, q, "LocaleFormat", "localization.locale_format.updated", arg.ID, scope[0], corr, map[string]any{"deleted": true})
	})
	return httpx.MapDBError(err, "")
}

func (r *LocalizationRepository) UpsertUserLanguagePreference(ctx context.Context, scope []uuid.UUID, arg localizationdb.UpsertUserLanguagePreferenceParams) (localizationdb.UpsertUserLanguagePreferenceRow, error) {
	var out localizationdb.UpsertUserLanguagePreferenceRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetLanguageByCode(ctx, arg.LanguageCode); errors.Is(e, pgx.ErrNoRows) {
			return httpx.Unprocessable("UNKNOWN_LANGUAGE", "language code is not configured")
		} else if e != nil {
			return e
		}
		var e error
		out, e = q.UpsertUserLanguagePreference(ctx, arg)
		return e
	})
	return out, httpx.MapDBError(err, "")
}

func (r *LocalizationRepository) GetUserLanguagePreference(ctx context.Context, scope []uuid.UUID, orgID, userRef uuid.UUID) (localizationdb.GetUserLanguagePreferenceRow, error) {
	var out localizationdb.GetUserLanguagePreferenceRow
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetUserLanguagePreference(ctx, localizationdb.GetUserLanguagePreferenceParams{
			OrganizationID: orgID, UserRef: userRef,
		})
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("user language preference not found")
		}
		return e
	})
	return out, err
}

func (r *LocalizationRepository) UpsertOrganizationLanguage(ctx context.Context, scope []uuid.UUID, arg localizationdb.UpsertOrganizationLanguageParams) (localizationdb.UpsertOrganizationLanguageRow, error) {
	var out localizationdb.UpsertOrganizationLanguageRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetLanguageByCode(ctx, arg.DefaultLanguageCode); errors.Is(e, pgx.ErrNoRows) {
			return httpx.Unprocessable("UNKNOWN_LANGUAGE", "default language code is not configured")
		} else if e != nil {
			return e
		}
		var e error
		out, e = q.UpsertOrganizationLanguage(ctx, arg)
		return e
	})
	return out, httpx.MapDBError(err, "")
}

func (r *LocalizationRepository) GetOrganizationLanguage(ctx context.Context, scope []uuid.UUID, orgID, orgRef uuid.UUID) (localizationdb.GetOrganizationLanguageRow, error) {
	var out localizationdb.GetOrganizationLanguageRow
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetOrganizationLanguage(ctx, localizationdb.GetOrganizationLanguageParams{
			OrganizationID: orgID, OrganizationRef: orgRef,
		})
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("organization language not found")
		}
		return e
	})
	return out, err
}

func (r *LocalizationRepository) ListOrganizationLanguages(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]localizationdb.ListOrganizationLanguagesRow, int64, error) {
	var rows []localizationdb.ListOrganizationLanguagesRow
	var total int64
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if total, e = q.CountOrganizationLanguages(ctx); e != nil {
			return e
		}
		rows, e = q.ListOrganizationLanguages(ctx, localizationdb.ListOrganizationLanguagesParams{Limit: limit, Offset: offset})
		return e
	})
	return rows, total, err
}
