![ldapconsole, part of The Manticore Project](./.github/banner.png)

<p align="center">
      A cross-platform tool to query Active Directory over LDAP, interactively or in one-off commands, with colored results and XLSX export.
      <br>
      <a href="https://github.com/TheManticoreProject/ldapconsole/actions/workflows/release.yaml" title="Build"><img alt="Build and Release" src="https://github.com/TheManticoreProject/ldapconsole/actions/workflows/release.yaml/badge.svg"></a>
      <img alt="GitHub release (latest by date)" src="https://img.shields.io/github/v/release/TheManticoreProject/ldapconsole">
      <img alt="Go Report Card" src="https://goreportcard.com/badge/github.com/TheManticoreProject/ldapconsole">
      <br>
</p>

## Features

- [x] Authentications:
  - [x] Authenticate with password
  - [x] Authenticate with LM:NT hashes (Pass the Hash)
  - [x] Authenticate with Kerberos
  - [x] LDAP and LDAPS
- [x] Interactive mode
  - [x] Colored results
  - [x] Preset queries
  - [x] Configurable search base and search scope
  - [x] `diff` between the last two queries
- [x] Non-interactive mode
  - [x] Colored results
  - [x] Exportable to XLSX format with option `--xlsx`

## Installation

Download a binary for your OS and architecture from [GitHub Releases](https://github.com/TheManticoreProject/ldapconsole/releases), or build from the repository root with Go 1.25 or newer.

```bash
go build -ldflags="-s -w" -o manticore-ldapconsole .
```

## Usage

```text
$ ./manticore-ldapconsole --help
manticore-ldapconsole - by Remi GASCOU (Podalirius) @ TheManticoreProject - v2.1.0

Usage: manticore-ldapconsole --domain <string> --username <string> [--password <string>] [--hashes <string>] [--debug] [--quiet] --dc-ip <string> [--ldap-port <tcp port>] [--use-ldaps] [--use-kerberos] [--query <string>] [--attribute <string>] [--xlsx <string>]


  Authentication:
    -d, --domain <string>   Active Directory domain to authenticate to.
    -u, --username <string> User to authenticate as.
    -p, --password <string> Password to authenticate with. (default: "")
    -H, --hashes <string>   NT/LM hashes, format is LMhash:NThash. (default: "")

  Configuration:
    --debug         Debug mode. (default: false)
    --quiet         Hide the banner and authentication progress. (default: false)

  LDAP Connection Settings:
    -dc, --dc-ip <string>       Hostname or IP address of the domain controller.
    -lp, --ldap-port <tcp port> LDAP server port. LDAPS uses port 636 in place of the default LDAP port. (default: 389)
    -L, --use-ldaps             Use certificate-verified LDAPS. (default: false)
    -k, --use-kerberos          Use Kerberos authentication. (default: false)

  Non-interactive query:
    -q, --query <string>     Run a single LDAP query. (default: "")
    -a, --attribute <string> Attributes to extract. Can be specified multiple times.
    -x, --xlsx <string>      Output results of the query to an XLSX file. (default: "")
```

With a password over plain LDAP, the client uses NTLM sealing. For LDAPS,
use a domain controller name that matches its certificate. The default LDAPS
port is 636.

### Interactive mode

```bash
./manticore-ldapconsole -u user1 -p "$LDAP_PASSWORD" -d lab.example --dc-ip dc.lab.example --use-ldaps
```

Available console commands:

| Command       | Description                                                              |
|---------------|--------------------------------------------------------------------------|
| `query`       | Perform an LDAP query. Use `query <filter> [select <attr1> <attr2> ...]`. |
| `presetquery` | Run a builtin preset query (e.g. `all_users`, `all_kerberoastables`).    |
| `rootdse`     | Query the RootDSE of the server.                                         |
| `searchbase`  | Set the search base (a distinguishedName or a dotted FQDN).              |
| `searchscope` | Set the search scope (`BASE`, `LEVEL` or `SUBTREE`).                     |
| `infos`       | Print information about the remote LDAP server.                          |
| `diff`        | Show the differences between the last two queries.                       |
| `help`        | Display the help message.                                                |
| `exit`        | Exit ldapconsole.                                                        |

### Extract the list of the computers with an obsolete OS to an Excel file

```bash
./manticore-ldapconsole -d lab.example -u user1 -p "$LDAP_PASSWORD" --dc-ip dc.lab.example --use-ldaps \
  -q '(&(objectCategory=Computer)(|(operatingSystem=Windows 2000*)(operatingSystem=Windows Vista*)(operatingSystem=Windows XP*)(operatingSystem=Windows 7*)(operatingSystem=Windows 8*)(operatingSystem=Windows Server 200*)(operatingSystem=Windows Server 2012*)))' \
  -a 'operatingSystem' -a 'operatingSystemVersion' -x ComputersWithObsoleteOSes.xlsx
```

## Demonstration

This one-off query ran against a synthetic LDAP directory on loopback. ANSI color codes were removed from the captured output.

```text
$ ./manticore-ldapconsole --quiet -d example.test -u fixture --dc-ip 127.0.0.1 \
  --ldap-port 53957 --query '(objectClass=computer)' --attribute cn
│ cn=Build Host,dc=example,dc=test
    "cn": "Build Host",
[2026-12-29 15h06m49s.898009] └──> LDAP query returned 1 results.
```

## Contributing

Pull requests are welcome. Feel free to open an issue if you want to add other features.

## Credits

  - [Podalirius](https://github.com/p0dalirius) for the creation of the original [ldapconsole](https://github.com/p0dalirius/ldapconsole) project in Python.
