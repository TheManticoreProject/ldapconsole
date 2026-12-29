package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/TheManticoreProject/Manticore/logger"
	"github.com/TheManticoreProject/Manticore/network/ldap"
	"github.com/TheManticoreProject/Manticore/windows/credentials"
	"github.com/TheManticoreProject/goopts/parser"
	"github.com/TheManticoreProject/ldapconsole/core"
)

const VERSION = "2.1.0"
const executableName = "manticore-ldapconsole"

var (
	// Configuration
	debug bool
	quiet bool

	// Non-interactive mode
	query      string
	attributes []string
	xlsxOutput string

	// Authentication
	authDomain   string
	authUsername string
	authPassword string
	authHashes   string

	// LDAP Connection Settings
	domainController string
	ldapPort         int
	useLdaps         bool
	useKerberos      bool
)

func parseArgs() {
	ap := parser.ArgumentsParser{
		Banner: fmt.Sprintf("%s - by Remi GASCOU (Podalirius) @ TheManticoreProject - v%s", executableName, VERSION),
	}
	ap.SetOptShowBannerOnHelp(true)

	// Configuration flags
	configGroup, err := ap.NewArgumentGroup("Configuration")
	if err != nil {
		logger.Warnf("Error creating configuration argument group: %s", err)
	} else {
		configGroup.NewBoolArgument(&debug, "", "--debug", false, "Debug mode.")
		configGroup.NewBoolArgument(&quiet, "", "--quiet", false, "Hide the banner and authentication progress.")
	}

	// Non-interactive query flags
	queryGroup, err := ap.NewArgumentGroup("Non-interactive query")
	if err != nil {
		logger.Warnf("Error creating query argument group: %s", err)
	} else {
		queryGroup.NewStringArgument(&query, "-q", "--query", "", false, "Run a single LDAP query.")
		queryGroup.NewListOfStringsArgument(&attributes, "-a", "--attribute", []string{}, false, "Attributes to extract. Can be specified multiple times.")
		queryGroup.NewStringArgument(&xlsxOutput, "-x", "--xlsx", "", false, "Output results of the query to an XLSX file.")
	}

	// LDAP Connection Settings
	ldapGroup, err := ap.NewArgumentGroup("LDAP Connection Settings")
	if err != nil {
		logger.Warnf("Error creating LDAP connection argument group: %s", err)
	} else {
		ldapGroup.NewStringArgument(&domainController, "-dc", "--dc-ip", "", true, "Hostname or IP address of the domain controller.")
		ldapGroup.NewTcpPortArgument(&ldapPort, "-lp", "--ldap-port", 389, false, "LDAP server port. LDAPS uses port 636 in place of the default LDAP port.")
		ldapGroup.NewBoolArgument(&useLdaps, "-L", "--use-ldaps", false, "Use certificate-verified LDAPS.")
		ldapGroup.NewBoolArgument(&useKerberos, "-k", "--use-kerberos", false, "Use Kerberos authentication.")
	}

	// Authentication flags
	authGroup, err := ap.NewArgumentGroup("Authentication")
	if err != nil {
		logger.Warnf("Error creating authentication argument group: %s", err)
	} else {
		authGroup.NewStringArgument(&authDomain, "-d", "--domain", "", true, "Active Directory domain to authenticate to.")
		authGroup.NewStringArgument(&authUsername, "-u", "--username", "", true, "User to authenticate as.")
		authGroup.NewStringArgument(&authPassword, "-p", "--password", "", false, "Password to authenticate with.")
		authGroup.NewStringArgument(&authHashes, "-H", "--hashes", "", false, "NT/LM hashes, format is LMhash:NThash.")
	}

	ap.Parse()
}

func main() {
	parseArgs()
	if debug {
		logger.SetLevel(logger.LevelDebug)
	}
	if err := run(); err != nil {
		logger.Warn(err.Error())
		os.Exit(1)
	}
}

func run() error {
	if !quiet {
		logger.Printf("%s v%s - by Remi GASCOU (Podalirius) @ TheManticoreProject", executableName, VERSION)
	}

	// Set up credentials
	creds, err := credentials.NewCredentials(authDomain, authUsername, authPassword, authHashes)
	if err != nil {
		return fmt.Errorf("Error creating credentials: %w", err)
	}

	port := ldapPort
	if useLdaps && port == 389 {
		port = 636
	}

	if !quiet {
		if authDomain != "" {
			logger.Infof("Trying to authenticate as %q on %s ...", authDomain+"\\"+authUsername, domainController)
		} else {
			logger.Infof("Trying to authenticate as %q on %s ...", authUsername, domainController)
		}
	}

	// Init the LDAP session
	ldapSession, err := ldap.NewSession(domainController, port, creds, useLdaps, useKerberos)
	if err != nil {
		return fmt.Errorf("Error creating LDAP session: %w", err)
	}
	defer ldapSession.Close()
	if !useLdaps && !useKerberos && creds.GetPassword() != "" && !creds.CanPassTheHash() {
		ldapSession.SetNTLMSealing()
	}

	success, err := ldapSession.Connect()
	if err != nil {
		return fmt.Errorf("Error connecting to LDAP server: %w", err)
	}
	if !success {
		return fmt.Errorf("Error connecting to LDAP server")
	}
	if !quiet {
		logger.Info("Authentication successful.")
	}

	// Resolve the default search base from the RootDSE
	rootDSE, err := ldapSession.GetRootDSE()
	if err != nil {
		return fmt.Errorf("Error fetching RootDSE: %w", err)
	}
	searchBase := rootDSE.GetEqualFoldAttributeValue("defaultNamingContext")

	searcher := core.NewLDAPSearcher(ldapSession, debug)

	// Non-interactive mode: a single query was passed on the command line
	if strings.TrimSpace(query) != "" {
		queryAttributes := attributes
		if len(queryAttributes) == 0 {
			queryAttributes = []string{"*"}
		}

		results, err := searcher.Query(searchBase, query, queryAttributes, ldap.ScopeWholeSubtree)
		if err != nil {
			return fmt.Errorf("Error performing LDAP query: %w", err)
		}

		if xlsxOutput != "" {
			logger.Infof("Exporting %d results to %s ...", len(results), xlsxOutput)
			if err := core.ExportToXLSX(xlsxOutput, results, queryAttributes); err != nil {
				return fmt.Errorf("Error exporting to XLSX: %w", err)
			}
			logger.Info("Export complete.")
		} else {
			core.PrintResults(results)
			logger.Printf("└──> LDAP query returned %d results.", len(results))
		}
		return nil
	}

	// Interactive mode
	console := core.NewConsole(searcher, searchBase)
	console.Run()

	return nil
}
