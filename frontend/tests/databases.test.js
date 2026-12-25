import { test } from 'node:test'
import assert from 'node:assert/strict'
import { formatDatabases, parseDatabases } from '../src/databases.js'

test('only a genuinely empty input means all accessible databases', () => {
  assert.deepEqual(parseDatabases(''), { database: '', additionalDatabases: [] })
  assert.equal(formatDatabases({ database: '' }), '')
  for (const text of [' ', ',，', '""', 'one,', ',two', 'a, ,b', 'a，，b', 'a\0b', '"half', '"a"b', 'a""']) {
    const result = parseDatabases(text)
    assert.ok(result.error, text)
    assert.equal(Object.hasOwn(result, 'database'), false)
  }
})

test('accepts comma styles, strips whitespace and deduplicates exact names in order', () => {
  assert.deepEqual(parseDatabases(' orders ， reports, orders, Reports , "logs,2025" '), {
    database: 'orders', additionalDatabases: ['reports', 'Reports', 'logs,2025']
  })
})

test('legacy literal names survive editing and saving without splitting', () => {
  for (const database of ['one,two', '，', 'a"b', '"a"', 'normal', 'a，"b",c']) {
    const saved = parseDatabases(formatDatabases({ database }))
    assert.deepEqual(saved, { database, additionalDatabases: [] })
  }
  const selection = {database: 'a,b', additionalDatabases: ['测试，库', 'name"with"quotes']}
  assert.deepEqual(parseDatabases(formatDatabases(selection)), selection)
})

test('matches backend limits by distinct name count and UTF-8 byte length', () => {
  const names = Array.from({length: 128}, (_, n) => 'db' + n).join(',')
  assert.equal(parseDatabases(names).additionalDatabases.length, 127)
  assert.equal(parseDatabases(names + ',extra').error, 'databaseCount')
  assert.equal(parseDatabases('库'.repeat(85)).database, '库'.repeat(85))
  assert.equal(parseDatabases('库'.repeat(85) + '1').error, 'databaseLength')
})
