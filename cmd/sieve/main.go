package main

import (
	"fmt"
	"log/slog"
	"os"
	"reflect"
	"strings"

	"github.com/adamkirk/sieve/internal/config"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

type runEHandlerFunc func(cmd *cobra.Command, args []string) error
type runHandlerFunc func(cmd *cobra.Command, args []string)

const configFileName = "sieve.yaml"

var (
	version string = "dev"
	commit  string = "none"
	date    string = "unknown"
)

var svcContainer *services = &services{}

var rootCmd = &cobra.Command{
	Use:               "sieve",
	Short:             "Sieve can take a subset of data from a DB and import it to another.",
	RunE:              handleGroup,
	PersistentPreRunE: loadConfig,
	SilenceUsage:      true,
	Annotations: map[string]string{
		"skip_config": "true",
	},
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show the current version you're using.",
	Run:   errorHandlerWrapper(handleVersion, 1),
	Annotations: map[string]string{
		"skip_config": "true",
	},
}

var utilCmd = &cobra.Command{
	Use:   "util",
	Short: "Utility commands, mainly helper type commands for internal use.",
	RunE:  handleGroup,
	Annotations: map[string]string{
		"skip_config": "true",
	},
}

var utilGenDocsCmd = &cobra.Command{
	Use:   "gen-docs",
	Short: "Generates markdown documentation for the CLI.",
	Run:   errorHandlerWrapper(handleUtilGenDocs, 1),
	Annotations: map[string]string{
		"skip_config": "true",
	},
}

var showConfigCmd = &cobra.Command{
	Use:   "show-config",
	Short: "Shows the loaded config.",
	Long:  "Includes any environment or flag overrides, that should be applied",
	Run:   errorHandlerWrapper(handleShowConfigCmd, 1),
}

func errorHandlerWrapper(f runEHandlerFunc, errorExitCode int) runHandlerFunc {
	return func(cmd *cobra.Command, args []string) {
		err := f(cmd, args)

		if err != nil {
			// Set as a debug level here as it should already be logged earlier
			// in the stack
			slog.Debug("unhandled error", "err", err)
			os.Exit(errorExitCode)
		}
	}
}

// bindVipersEnvsFromStruct is a bit of a workaround for dodgy viper behaviour.
// One would assume that "AutomaticEnv" does this, but thats not actually very
// automatic, and we still need to bind each env to the relevant key aparrently.
// This does so by recursing through the config struct and binding each key.
func bindVipersEnvsFromStruct(prefix string, t reflect.Type) {
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// use yaml tag if present, otherwise field name
		key := field.Tag.Get("yaml")
		if key == "" {
			key = strings.ToLower(field.Name)
		}

		if prefix != "" {
			key = prefix + "." + key
		}

		if field.Type.Kind() == reflect.Struct {
			bindVipersEnvsFromStruct(key, field.Type)
		} else {
			_ = viper.BindEnv(key)
		}
	}
}

func loadConfig(cmd *cobra.Command, args []string) error {
	_, found := cmd.Annotations["skip_config"]

	if found {
		return nil
	}

	configPath, err := cmd.Flags().GetString("config")

	if err != nil {
		return err
	}

	// Tell viper to replace . in nested path with underscores
	// e.g. logging.level becomes LOGGING_LEVEL
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	viper.SetEnvPrefix("sieve")
	viper.AutomaticEnv()
	viper.SetConfigFile(configPath)

	if _, err := os.Stat(configPath); err != nil {
		return err
	}

	err = viper.ReadInConfig()
	cobra.CheckErr(err)

	bindVipersEnvsFromStruct("", reflect.TypeOf(config.Config{}))

	cfg, err := config.LoadConfig(svcContainer.GetFs(), configPath)

	if err != nil {
		return err
	}

	svcContainer.config = cfg

	return viper.Unmarshal(svcContainer.config)
}

func handleGroup(cmd *cobra.Command, _ []string) error {
	return cmd.Help()
}

func defaultConfigPath() string {
	wd, err := os.Getwd()

	cobra.CheckErr(err)

	return fmt.Sprintf("%s/%s", wd, configFileName)
}

func init() {
	// Persistent flags
	rootCmd.PersistentFlags().String("log-level", "error", "Log level to use, one of: debug, info, warn, error, none. Defaults to none, as most errors are already surfaced anyway.")
	rootCmd.PersistentFlags().String("log-format", "json", "log format to use")
	cobra.CheckErr(viper.BindPFlag("logging.level", rootCmd.PersistentFlags().Lookup("log-level")))
	cobra.CheckErr(viper.BindPFlag("logging.format", rootCmd.PersistentFlags().Lookup("log-format")))

	rootCmd.PersistentFlags().String("config", defaultConfigPath(), "The path to find the sieve config, defaults to '${working_directory}/sieve.yaml'")

	// Version
	versionCmd.Flags().Bool("short", false, "Show only the version, excluding commit and date information.")
	rootCmd.AddCommand(versionCmd)

	// Utils
	utilCmd.AddCommand(utilGenDocsCmd)

	rootCmd.AddCommand(utilCmd)

	rootCmd.AddCommand(showConfigCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
