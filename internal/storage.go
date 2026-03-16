package tasks

import (
	"encoding/json"
	"os"
)

const storageFileName = "tasks.json"

func LoadTasks() (*Tasks, error) {
	var t Tasks
	data, err := os.ReadFile(storageFileName)

	if err != nil {
		if os.IsNotExist(err) {
			return &Tasks{}, nil
		}

		return nil, err
	}

	err = json.Unmarshal(data, &t)
	if err != nil {
		return nil, err
	}

	return &t, nil
}

func (t *Tasks) Save() error {
	b, err := json.MarshalIndent(t, "", "\t")
	if err != nil {
		return err
	}

	return os.WriteFile(storageFileName, b, 0644)
}