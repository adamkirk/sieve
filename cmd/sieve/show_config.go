package main

import (
	"fmt"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

func handleShowConfigCmd(cmd *cobra.Command, _ []string) error {
	b, err := yaml.Marshal(svcContainer.config)

	if err != nil {
		return err
	}

	fmt.Println(string(b))

	return nil
}
