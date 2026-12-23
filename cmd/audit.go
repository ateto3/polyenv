package cmd

import (
	"fmt"
	"os"
	"sort"

	"github.com/abazo/polyenv/internal/audit"
	"github.com/abazo/polyenv/internal/config"
	"github.com/abazo/polyenv/internal/downloader"
	"github.com/spf13/cobra"
)

var auditVulns bool

var auditCmd = &cobra.Command{
	Use:   "audit",
	Short: "Verify integrity of the local environment and check for vulnerabilities",
	Long: `Audit the polyenv store: confirms that every tool recorded in
envlock.lock still matches its SHA-256 checksum. With --vulns, also queries
the OSV vulnerability database for tools that declare an 'ecosystem'
in envlock.toml (e.g. ecosystem = "Go").`,
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.LoadConfig("envlock.toml")
		if err != nil {
			fmt.Printf("Error loading config: %v\n", err)
			os.Exit(1)
		}

		lock, err := config.LoadLockFile("envlock.lock")
		if err != nil {
			fmt.Printf("Error loading lock file: %v\n", err)
			fmt.Printf("Run 'polyenv sync' first to generate the lockfile.\n")
			os.Exit(1)
		}

		storePath, err := downloader.GetStorePath()
		if err != nil {
			fmt.Printf("Error getting store path: %v\n", err)
			os.Exit(1)
		}

		reports := audit.Integrity(cfg, lock, storePath)
		sort.Slice(reports, func(i, j int) bool { return reports[i].Name < reports[j].Name })

		failed := false
		for _, rep := range reports {
			marker := "OK  "
			if rep.Status != "ok" {
				marker = "FAIL"
				failed = true
			}
			fmt.Printf("%s %-15s %-10s %s\n", marker, rep.Name, rep.Version, rep.Detail)
		}

		if auditVulns {
			fmt.Println("\nVulnerability check (OSV):")
			for name, tool := range cfg.Tools {
				if tool == nil || tool.Ecosystem == "" {
					continue
				}
				spec := tool.ForPlatform(downloader.CurrentPlatform())
				pkgName := tool.Package
				if pkgName == "" {
					pkgName = name
				}
				vulns, err := audit.CheckVulnerabilities(pkgName, spec.Version, tool.Ecosystem)
				if err != nil {
					fmt.Printf("  %-15s error: %v\n", name, err)
					continue
				}
				if len(vulns) == 0 {
					fmt.Printf("  %-15s no known vulnerabilities\n", name)
					continue
				}
				failed = true
				for _, v := range vulns {
					fmt.Printf("  %-15s %s — %s\n", name, v.ID, v.Summary)
				}
			}
		}

		if failed {
			os.Exit(1)
		}
		fmt.Println("\nAudit passed.")
	},
}

func init() {
	auditCmd.Flags().BoolVar(&auditVulns, "vulns", false, "query OSV for known vulnerabilities (tools need an 'ecosystem' in envlock.toml)")
	rootCmd.AddCommand(auditCmd)
}
