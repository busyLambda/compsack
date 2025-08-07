package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/urfave/cli/v3"
	"gopkg.in/yaml.v2"
)

type Dockerfile struct {
	Services yaml.MapSlice `yaml:"services"`
}

func main() {
	command := cli.Command{
		Name:  "compSack",
		Usage: "compSack docker-compose.yaml order.txt -o docker-compose.yaml",
		Action: func(ctx context.Context, command *cli.Command) error {
			args := command.Args()

			if args.Len() < 2 {
				return fmt.Errorf("two positional arguments are required: <input_file> <config.txt>")
			}

			inputFile := args.Get(0)
			configFile := args.Get(1)

			fmt.Printf("Input File: %s\n", inputFile)
			fmt.Printf("Config File: %s\n", configFile)

			configF, err := os.Open(configFile)
			if err != nil {
				fmt.Println(err.Error())
				return err
			}

			byts, err := io.ReadAll(configF)
			if err != nil {
				return err
			}

			order := strings.Split(string(byts), "\n")

			file, err := os.Open(inputFile)
			if err != nil {
				return err
			}

			byts, err = io.ReadAll(file)
			if err != nil {
				return err
			}

			var dockerFile Dockerfile
			err = yaml.Unmarshal(byts, &dockerFile)
			if err != nil {
				log.Fatalf("Error unmarshalling YAML: %v", err)
			}

			var reorderedServices yaml.MapSlice

			for _, desiredName := range order {
				for _, item := range dockerFile.Services {
					if serviceName, ok := item.Key.(string); ok && serviceName == desiredName {
						reorderedServices = append(reorderedServices, item)
						break
					}
				}
			}

			for _, item := range dockerFile.Services {
				found := false
				for _, desiredName := range order {
					if serviceName, ok := item.Key.(string); ok && serviceName == desiredName {
						found = true
						break
					}
				}
				if !found {
					reorderedServices = append(reorderedServices, item)
				}
			}

			dockerFile.Services = reorderedServices

			modifiedYAML, err := yaml.Marshal(&dockerFile)
			if err != nil {
				log.Fatalf("Error marshalling YAML: %v", err)
			}

			err = os.WriteFile("config_modified.yaml", modifiedYAML, 0644)
			if err != nil {
				log.Fatalf("Error writing modified YAML file: %v", err)
			}

			fmt.Println("Finished...")

			return nil
		},
		ArgsUsage: "[input_file] [config.txt]",
	}

	command.Run(context.Background(), os.Args)
}
