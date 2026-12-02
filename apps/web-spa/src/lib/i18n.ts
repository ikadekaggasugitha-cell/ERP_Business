import i18n from 'i18next';
import { initReactI18next } from 'react-i18next';
import enTranslation from '../locales/en.json';
import idTranslation from '../locales/id.json';
import type { AppLocale } from '../types';

const STORAGE_KEY = 'erp_locale';

function readInitialLocale(): AppLocale {
  if (typeof window === 'undefined') return 'id';
  try {
    const saved = window.localStorage.getItem(STORAGE_KEY);
    return saved === 'en' ? 'en' : 'id';
  } catch {
    return 'id';
  }
}

export const resources = {
  id: { translation: idTranslation },
  en: { translation: enTranslation },
} as const;

if (!i18n.isInitialized) {
  void i18n.use(initReactI18next).init({
    resources,
    lng: readInitialLocale(),
    fallbackLng: 'id',
    interpolation: {
      escapeValue: false,
    },
  });
}

export default i18n;
