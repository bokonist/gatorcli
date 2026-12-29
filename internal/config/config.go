package config

/*
This package should have the following functionality exported so the main package can use it:

    Export a Config struct that represents the JSON file structure, including struct tags.

    Export a Read function that reads the JSON file found at ~/.gatorconfig.json and returns a Config struct. It should read the file from the HOME directory,
then decode the JSON string into a new Config struct. I used os.UserHomeDir to get the location of HOME.

    Export a SetUser method on the Config struct that writes the config struct to the JSON file after setting the current_user_name field.

I also wrote a few non-exported helper functions and added a constant to hold the filename.

    getConfigFilePath() (string, error)

    write(cfg Config) error

    const configFileName = ".gatorconfig.json"

But you can implement the internals of the package however you like.

*/
import (
	"encoding/json"
	"os"
	"path/filepath"
)

const configFileName = ".gatorconfig.json"

func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(homeDir, configFileName), nil
}
func write(cfg Config) error {
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}

	filePath, err := getConfigFilePath()
	if err != nil {
		return err
	}
	err = os.WriteFile(filePath, data, 0600)

	if err != nil {
		return err
	}
	return nil
}

type Config struct {
	DBURL    string `json:"db_url"`
	Username string `json:"current_user_name"`
}

func Read() (Config, error) {
	filePath, err := getConfigFilePath()
	if err != nil {
		return Config{}, err
	}
	data, err := os.ReadFile(filePath)
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	err = json.Unmarshal(data, &cfg)
	if err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (cfg Config) SetUser(username string) error {
	cfg.Username = username
	err := write(cfg)
	if err != nil {
		return err
	}
	return nil
}
