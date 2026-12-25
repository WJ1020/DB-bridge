import { t } from './i18n'

// Resolve on each call so a delayed desktop runtime can be retried.
export function call(method, ...args) {
  const fn = window.go?.main?.App?.[method]
  if (!fn) throw new Error(t('unavailable'))
  return fn(...args)
}

export const message = err => err?.message || String(err || t('failed'))
export const engineName = engine => engine === 'postgres' ? 'PostgreSQL' : 'MySQL'
export const defaults = () => ({
  id: '', name: '', engine: 'mysql', host: '', port: 3306, database: '', user: '',
  tls: true, enabled: false, readOnly: true, maxRows: 500, timeout: 30,
})
