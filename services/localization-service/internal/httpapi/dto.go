package httpapi

import (
	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/localization-service/internal/localizationdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type languageReq struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	IsActive   *bool  `json:"isActive,omitempty"`
	IsFallback *bool  `json:"isFallback,omitempty"`
}

type languageResp struct {
	ID         uuid.UUID `json:"id"`
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	IsActive   bool      `json:"isActive"`
	IsFallback bool      `json:"isFallback"`
	IsSystem   bool      `json:"isSystem"`
	RowVersion int32     `json:"rowVersion"`
}

func languageDTO(l localizationdb.LocLanguage) languageResp {
	return languageResp{ID: l.ID, Code: l.Code, Name: l.Name, IsActive: l.IsActive, IsFallback: l.IsFallback, IsSystem: l.OrganizationID == platform.SystemOrgID, RowVersion: l.RowVersion}
}

type translationReq struct {
	LanguageCode  string  `json:"languageCode"`
	ResourceKey   string  `json:"resourceKey"`
	ResourceValue string  `json:"resourceValue"`
	Module        *string `json:"module,omitempty"`
}

type translationResp struct {
	ID            uuid.UUID `json:"id"`
	LanguageCode  string    `json:"languageCode"`
	ResourceKey   string    `json:"resourceKey"`
	ResourceValue string    `json:"resourceValue"`
	Module        *string   `json:"module,omitempty"`
	IsSystem      bool      `json:"isSystem"`
	RowVersion    int32     `json:"rowVersion"`
}

func translationDTO(t localizationdb.LocTranslation) translationResp {
	return translationResp{
		ID: t.ID, LanguageCode: t.LanguageCode, ResourceKey: t.ResourceKey,
		ResourceValue: t.ResourceValue, Module: t.Module, IsSystem: t.OrganizationID == platform.SystemOrgID, RowVersion: t.RowVersion,
	}
}

type localeFormatReq struct {
	LocaleCode     string `json:"localeCode"`
	DateFormat     string `json:"dateFormat"`
	NumberFormat   string `json:"numberFormat"`
	CurrencyFormat string `json:"currencyFormat"`
}

type localeFormatResp struct {
	ID             uuid.UUID `json:"id"`
	LocaleCode     string    `json:"localeCode"`
	DateFormat     string    `json:"dateFormat"`
	NumberFormat   string    `json:"numberFormat"`
	CurrencyFormat string    `json:"currencyFormat"`
	IsSystem       bool      `json:"isSystem"`
	RowVersion     int32     `json:"rowVersion"`
}

func localeFormatDTO(l localizationdb.LocLocaleFormat) localeFormatResp {
	return localeFormatResp{
		ID: l.ID, LocaleCode: l.LocaleCode, DateFormat: l.DateFormat,
		NumberFormat: l.NumberFormat, CurrencyFormat: l.CurrencyFormat, IsSystem: l.OrganizationID == platform.SystemOrgID, RowVersion: l.RowVersion,
	}
}
