package end_to_end_test

import (
	"os/exec"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestEndToEnd(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "EndToEnd Suite")
}

/* This function is a helper function to execute pxf-cli and return a session
 * to allow checking its output.
 */
func runCli(commandStr string, args ...string) string {
	command := exec.Command(commandStr, args...)
	output, _ := command.CombinedOutput()
	return string(output)
}

var _ = Describe("pxf-cli", func() {

	pxfCliPath := "../build/pxf-cli"

	It("returns unknown command when invalid arg is given", func() {
		output := runCli(pxfCliPath, "invalid")
		Expect(output).To(ContainSubstring(`unknown command "invalid" for "pxf"`))
	})

	It("returns help when no args are given", func() {
		output := runCli(pxfCliPath)
		Expect(output).To(ContainSubstring("Usage: pxf cluster <command>"))
	})

	It("returns help when --help flag is given", func() {
		output := runCli(pxfCliPath, "--help")
		Expect(output).To(ContainSubstring("Usage: pxf cluster <command"))
	})

	It("returns help when --version flag is given", func() {
		output := runCli(pxfCliPath, "--version")
		Expect(output).To(ContainSubstring("PXF version"))
	})

	for _, group := range []string{"host", "cluster"} {
		It("rejects an unknown "+group+" command", func() {
			cmd := exec.Command(pxfCliPath, group, "sttaus")
			output, err := cmd.CombinedOutput()
			Expect(err).To(HaveOccurred())
			Expect(cmd.ProcessState.ExitCode()).To(Equal(1))
			Expect(string(output)).To(ContainSubstring(`unknown command "sttaus"`))
		})
	}

	It("lists host commands separately from status flags", func() {
		output := runCli(pxfCliPath, "host", "--help")
		Expect(output).To(ContainSubstring("Usage: pxf-cli host <command>"))
		Expect(output).To(ContainSubstring("status"))
		Expect(output).NotTo(ContainSubstring("--attempts"))
	})

	It("shows the command path and flags for host status", func() {
		output := runCli(pxfCliPath, "host", "status", "--help")
		Expect(output).To(ContainSubstring("Usage: pxf-cli host status [flags]"))
		Expect(output).To(ContainSubstring("--attempts"))
	})

	It("keeps the cluster help command available", func() {
		output, err := exec.Command(pxfCliPath, "cluster", "help").CombinedOutput()
		Expect(err).NotTo(HaveOccurred())
		Expect(string(output)).To(ContainSubstring("Usage: pxf cluster <command>"))
	})
})
