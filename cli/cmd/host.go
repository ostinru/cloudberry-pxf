// Licensed to the Apache Software Foundation (ASF) under one
// or more contributor license agreements.  See the NOTICE file
// distributed with this work for additional information
// regarding copyright ownership.  The ASF licenses this file
// to you under the Apache License, Version 2.0 (the
// "License"); you may not use this file except in compliance
// with the License.  You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package cmd

import (
	"errors"
	"fmt"
	"os"

	"pxf-cli/internal/host"

	"github.com/spf13/cobra"
)

func init() {
	hostCmd := &cobra.Command{
		Use:   "host",
		Short: "Manage PXF on the local host",
	}
	hostCmd.SetUsageTemplate(`Usage: pxf-cli host status [flags]
{{if .HasAvailableLocalFlags}}
Flags:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}
`)
	hostCmd.AddCommand(newHostStatusCommand())
	rootCmd.AddCommand(hostCmd)
}

func newHostStatusCommand() *cobra.Command {
	var port, attempts, verboseAfter int
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Check whether the local PXF server is healthy",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if port < 1 || port > 65535 {
				return errors.New("--port must be between 1 and 65535")
			}
			if attempts < 1 {
				return errors.New("--attempts must be positive")
			}
			if verboseAfter < 0 {
				return errors.New("--verbose-after must be non-negative")
			}

			cmd.SilenceUsage = true
			err := host.Status(cmd.Context(), port, attempts, func(attempt int) {
				if attempt >= verboseAfter {
					fmt.Fprintf(cmd.OutOrStdout(), "PXF not responding, re-trying after 1 second (attempt number %d)\n", attempt)
				}
			})
			if logDir := os.Getenv("PXF_LOGDIR"); errors.Is(err, host.ErrInaccessible) && logDir != "" {
				return fmt.Errorf("%w. Check logs (%s) for more information", err, logDir)
			}
			return err
		},
	}
	cmd.Flags().IntVar(&port, "port", 5888, "local PXF port")
	cmd.Flags().IntVar(&attempts, "attempts", 1, "maximum number of startup probes, one second apart")
	cmd.Flags().IntVar(&verboseAfter, "verbose-after", 0, "start reporting retries after this many failed probes")
	return cmd
}
