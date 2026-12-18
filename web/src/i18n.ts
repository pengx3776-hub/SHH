import en from '../locales/en-US.json';
import zh from '../locales/zh-CN.json';

type Locale = 'en-US' | 'zh-CN';
type Messages = Record<string, string>;

const catalogs: Record<Locale, Messages> = { 'en-US': en, 'zh-CN': zh };
const STORAGE_KEY = 'shh.locale';

function isLocale(value: string | null): value is Locale {
  return value === 'en-US' || value === 'zh-CN';
}

function initialLocale(): Locale {
  const saved = localStorage.getItem(STORAGE_KEY);
  if (isLocale(saved)) return saved;
  const browser = navigator.languages?.[0] ?? navigator.language;
  return browser.toLowerCase().startsWith('zh') ? 'zh-CN' : 'en-US';
}

let currentLocale = initialLocale();
const listeners = new Set<() => void>();

export function getLocale(): Locale { return currentLocale; }
export function setLocale(locale: Locale): void {
  currentLocale = locale;
  localStorage.setItem(STORAGE_KEY, locale);
  document.documentElement.lang = locale;
  document.documentElement.dir = locale === 'ar' ? 'rtl' : 'ltr';
  listeners.forEach((listener) => listener());
}
export function subscribeLocale(listener: () => void): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}
export function t(key: string, values: Record<string, string | number> = {}): string {
  const template = catalogs[currentLocale][key] ?? catalogs['en-US'][key] ?? key;
  return template.replace(/\{([A-Za-z_][\w.-]*)\}/g, (_, name: string) => String(values[name] ?? `{${name}}`));
}

document.documentElement.lang = currentLocale;
