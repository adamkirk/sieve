package main

import (
	"github.com/adamkirk/sieve/internal/config"
	"github.com/adamkirk/sieve/internal/github"
	"github.com/spf13/afero"
)

type services struct {
	fs afero.Fs

	config *config.Config

	githubClient *github.GithubClient
}

func (s *services) GetFs() afero.Fs {
	if s.fs != nil {
		return s.fs
	}

	s.fs = afero.NewOsFs()

	return s.fs
}

// func getConfigFilePath() string {
// 	wd, err := os.Getwd()
// 	cobra.CheckErr(err)

// 	configFile := fmt.Sprintf("%s/%s", wd, configFileName)

// 	if override, found := os.LookupEnv(configFileOverrideEnv); found {
// 		configFile = override
// 	}

// 	return configFile
// }

// func (s *services) GetConfig() *config.Config {
// 	if s.config != nil {
// 		return s.config
// 	}

// 	cfg, err := config.LoadConfig(
// 		s.GetFs(),
// 		getConfigFilePath(),
// 	)

// 	cobra.CheckErr(err)
// 	s.config = cfg

// 	return s.config
// }

func (s *services) GetGithubClient() *github.GithubClient {
	if s.githubClient != nil {
		return s.githubClient
	}

	s.githubClient = github.NewGithubClient()

	return s.githubClient
}
