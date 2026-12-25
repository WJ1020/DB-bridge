import { test } from 'node:test'
import assert from 'node:assert/strict'
import { useSSH } from '../src/ssh.js'

const fingerprint = 'SHA256:' + 'A'.repeat(43)
const saved = Object.freeze({
  host: 'jump.lan', port: 22, user: 'reader', auth: 'key', keyPath: '/keys/id_ed25519', fingerprint,
})

test('direct connections default to off, new tunnels default to local key authentication', () => {
  const tunnel = useSSH()
  assert.equal(tunnel.config, null)
  assert.equal(tunnel.changed, false)
  tunnel.toggle()
  assert.deepEqual(tunnel.config, {
    host: '', port: 22, user: '', auth: 'key', keyPath: '', fingerprint: '',
  })
  assert.equal(tunnel.changed, true)
  tunnel.secret = 'passphrase'
  assert.ok(!JSON.stringify(tunnel.config).includes('passphrase'))
  tunnel.toggle()
  assert.equal(tunnel.secret, '')
  assert.equal(tunnel.changed, false)
})

test('any SSH change invalidates typed credentials and leaves the persisted object intact', () => {
  for (const [field, value] of Object.entries({
    host: 'other.lan', port: 2222, user: 'other', auth: 'password', keyPath: '/other', fingerprint: '',
  })) {
    const tunnel = useSSH(saved)
    assert.equal(tunnel.changed, false)
    assert.notEqual(tunnel.config, saved)
    tunnel.secret = 'passphrase'
    tunnel.config[field] = value
    assert.equal(tunnel.secret, '', field)
    assert.equal(tunnel.changed, true, field)
    if (field === 'auth') assert.equal(tunnel.config.keyPath, '')
    if (field === 'host' || field === 'port') assert.equal(tunnel.config.fingerprint, '')
  }
  const tunnel = useSSH(saved)
  tunnel.toggle()
  assert.equal(tunnel.changed, true)
})

test('password profiles with an omitted key path retain credentials only while unchanged', () => {
  const tunnel = useSSH({ ...saved, auth: 'password', keyPath: undefined })
  assert.equal(tunnel.changed, false)
  tunnel.secret = 'password'
  tunnel.config.auth = 'key'
  assert.equal(tunnel.secret, '')
  assert.equal(tunnel.changed, true)
})

test('a fetched fingerprint is never pinned without trust, and a changed endpoint discards both', async () => {
  const tunnel = useSSH({ ...saved, fingerprint: '' })
  await tunnel.probe(async (...args) => {
    assert.deepEqual(args, ['jump.lan', 22])
    return fingerprint
  })
  assert.equal(tunnel.candidate, fingerprint)
  assert.equal(tunnel.config.fingerprint, '')
  tunnel.trust()
  assert.equal(tunnel.config.fingerprint, fingerprint)
  assert.equal(tunnel.candidate, '')
  await tunnel.probe(async () => fingerprint)
  tunnel.config.port = 2222
  tunnel.trust()
  assert.equal(tunnel.candidate, '')
  assert.equal(tunnel.config.fingerprint, '')
})

test('discard a late probe response after endpoint changes, manual pin, or tunnel shutdown', async () => {
  for (const change of [
    t => { t.config.host = 'different.lan'; t.config.host = saved.host },
    t => { t.config.fingerprint = 'other' },
    t => t.toggle(),
  ]) {
    const tunnel = useSSH(saved)
    const response = tunnel.probe(async () => fingerprint)
    change(tunnel)
    await response
    assert.equal(tunnel.candidate, '')
  }
})
