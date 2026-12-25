// Storage keeps names separate. Only the editor uses a comma-delimited string.
// Quote existing literal commas/quotes, including those saved by older builds.
export function formatDatabases({database, additionalDatabases}) {
  return [database, ...(additionalDatabases || [])].filter(Boolean).map(name =>
    /[,，"]/.test(name) ? '"' + name.replaceAll('"', '""') + '"' : name
  ).join(', ')
}

const encoder = new TextEncoder()

export function parseDatabases(input) {
  // An explicit empty field means all databases. Never drop empty or malformed
  // tokens and accidentally turn an invalid selection into broader access.
  if (input === '') return { database: '', additionalDatabases: [] }
  const names = new Set()
  const token = /(?:\s*"((?:[^"]|"")*)"\s*|([^",，]*))([,，]|$)/uy
  while (true) {
    const match = token.exec(input)
    if (!match) return { error: 'databaseQuotes' }
    const name = (match[1] === undefined ? match[2] : match[1].replaceAll('""', '"')).trim()
    if (!name || /\p{Cc}/u.test(name)) return { error: 'databaseInvalid' }
    if (encoder.encode(name).length > 255) return { error: 'databaseLength' }
    names.add(name)
    if (names.size > 128) return { error: 'databaseCount' }
    if (!match[3]) break
  }
  const [database, ...additionalDatabases] = names
  return { database, additionalDatabases }
}
