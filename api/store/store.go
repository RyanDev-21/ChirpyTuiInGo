package store

import (
	"os"
	"path/filepath"
)

func SaveTokens(tks []byte) error {
	configPath, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	folderPath := filepath.Join(configPath, "chirpy")
	if _, err := os.Stat(folderPath); os.IsNotExist(err) {
		err := os.Mkdir(folderPath, os.ModePerm)
		if err != nil {
			return err
		}
	}
	filePath := filepath.Join(folderPath, "tokens.json")
	err = os.WriteFile(filePath, tks, 0o664)
	if err != nil {
		return err
	}
	return nil
}
