package i18n

import (
	"encoding/json"
	"os"
)

var languages = map[string]map[string]string{}

func flattenMessages(prefix string, src map[string]any, dst map[string]string) {
	for k, v := range src {
		key := k
		if prefix != "" {
			key = prefix + "." + k
		}

		switch val := v.(type) {
		case string:
			dst[key] = val
		case map[string]any:
			flattenMessages(key, val, dst)
		}
	}
}

func LoadLanguage(lang string, file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}

	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	messages := make(map[string]string)
	flattenMessages("", raw, messages)
	languages[lang] = messages

	return nil
}

func T(lang, key string) string {
	if messages, ok := languages[lang]; ok {
		if value, ok := messages[key]; ok {
			return value
		}
	}

	if messages, ok := languages["en"]; ok {
		if value, ok := messages[key]; ok {
			return value
		}
	}

	return key
}
