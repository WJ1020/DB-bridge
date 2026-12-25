package clients

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// edit reports whether the original already contained our exact registration.
// Work on spans rather than serializing the user's other settings or secrets.
func (c Client) edit(data []byte, enabled bool) ([]byte, bool, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		if !enabled {
			return data, false, nil
		}
		return append([]byte(c.Config), '\n'), false, nil
	}
	if c.ID == "codex" {
		return editTOML(data, c.Config, enabled)
	}
	return editJSON(data, []byte(c.Config), enabled)
}

func editTOML(data []byte, config string, enabled bool) ([]byte, bool, error) {
	var doc map[string]any
	if toml.Unmarshal(data, &doc) != nil {
		return nil, false, errInvalid
	}
	servers, ok := doc["mcp_servers"].(map[string]any)
	if _, exists := doc["mcp_servers"]; exists && !ok {
		return nil, false, errInvalid
	}
	current, exists := servers[service]
	if !exists {
		if !enabled {
			return data, false, nil
		}
		sep := "\n"
		if bytes.Contains(data, []byte("\r\n")) {
			sep = "\r\n"
		}
		next := []byte(string(data) + sep + strings.ReplaceAll(config, "\n", sep) + sep)
		// In particular, TOML inline tables cannot be extended later.
		var check map[string]any
		if toml.Unmarshal(next, &check) != nil {
			return nil, false, errInvalid
		}
		return next, false, nil
	}

	// Only remove the stanza we generated, never a section with additional
	// settings, even if its command points to the same executable.
	var want map[string]any
	if toml.Unmarshal([]byte(config), &want) != nil || !reflect.DeepEqual(current, want["mcp_servers"].(map[string]any)[service]) {
		return nil, false, errConflict
	}
	raw := string(data)
	for _, sep := range []string{"\r\n", "\n"} {
		block := strings.ReplaceAll(config, "\n", sep)
		at := strings.Index(raw, block)
		if at < 0 || (at > 0 && raw[at-1] != '\n') || strings.Count(raw, block) != 1 {
			continue
		}
		end := at + len(block)
		if end < len(raw) {
			if !strings.HasPrefix(raw[end:], sep) {
				continue
			}
			end += len(sep)
		}
		if enabled {
			return data, true, nil
		}
		// Remove the separator inserted when appending our last stanza.
		if end == len(raw) && strings.HasSuffix(raw[:at], sep) {
			at -= len(sep)
		}
		return []byte(raw[:at] + raw[end:]), true, nil
	}
	return nil, false, errConflict
}

type member struct {
	previous int // end of previous value, or directly after the opening brace
	value    int // first byte of this value
	end      int // directly after this value
}

func members(data []byte) (map[string]member, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	token, err := dec.Token()
	if err != nil || token != json.Delim('{') {
		return nil, errInvalid
	}
	fields := make(map[string]member)
	last := int(dec.InputOffset())
	for dec.More() {
		key, err := dec.Token()
		s, ok := key.(string)
		var value json.RawMessage
		_, duplicate := fields[s]
		if err != nil || !ok || duplicate || dec.Decode(&value) != nil {
			return nil, errInvalid
		}
		end := int(dec.InputOffset())
		fields[s] = member{previous: last, value: end - len(value), end: end}
		last = end
	}
	return fields, nil
}

func insert(data, field []byte, comma bool) []byte {
	var out bytes.Buffer
	out.WriteByte('{')
	out.Write(field)
	if comma {
		out.WriteByte(',')
	}
	out.Write(data[1:])
	return out.Bytes()
}

func editJSON(data, config []byte, enabled bool) ([]byte, bool, error) {
	if !json.Valid(data) {
		return nil, false, errInvalid
	}
	raw := bytes.TrimSpace(data)
	root, err := members(raw)
	if err != nil {
		return nil, false, err
	}
	section, exists := root["mcpServers"]
	if !exists {
		if !enabled {
			return data, false, nil
		}
		return bytes.Replace(data, raw, insert(raw, bytes.TrimSuffix(config[1:len(config)-1], []byte("\n")), len(root) > 0), 1), false, nil
	}
	servers := raw[section.value:section.end]
	entries, err := members(servers)
	if err != nil {
		return nil, false, err
	}
	want, _ := members(config)
	mcp := config[want["mcpServers"].value:want["mcpServers"].end]
	specs, _ := members(mcp)
	expected := specs[service]
	entry, present := entries[service]
	if !present {
		if !enabled {
			return data, false, nil
		}
		updated := insert(servers, mcp[1:expected.end], len(entries) > 0)
		return splice(data, raw, section.value, section.end, updated), false, nil
	}
	current := servers[entry.value:entry.end]
	if _, err := members(current); err != nil {
		return nil, false, errConflict
	}
	var a, b any
	if json.Unmarshal(current, &a) != nil || json.Unmarshal(mcp[expected.value:expected.end], &b) != nil || !reflect.DeepEqual(a, b) {
		return nil, false, errConflict
	}
	if enabled {
		return data, true, nil
	}
	// Prune the wrapper only if we created its exact, previously absent form.
	if bytes.Equal(servers, mcp) {
		return remove(data, raw, section), true, nil
	}
	return splice(data, raw, section.value, section.end, remove(servers, servers, entry)), true, nil
}

func remove(data, raw []byte, field member) []byte {
	end := field.end
	if field.previous == 1 {
		if i := bytes.IndexByte(raw[end:], ','); i >= 0 {
			end += i + 1
		}
	}
	return splice(data, raw, field.previous, end, nil)
}

func splice(data, raw []byte, start, end int, replacement []byte) []byte {
	offset := bytes.Index(data, raw)
	return bytes.Join([][]byte{data[:offset+start], replacement, data[offset+end:]}, nil)
}
