// Package i18n translates public errors at the desktop and MCP boundaries.
package i18n

type publicError struct {
	message string
	cause   error
}

func (e *publicError) Error() string { return e.message }
func (e *publicError) Unwrap() error { return e.cause }

// Translate only displays exact, approved messages. Driver and system errors
// may contain passwords, SQL or local paths. Preserve those causes for errors.Is,
// but never interpolate them into a response, even in the default language.
func Translate(locale string, err error) error {
	if err == nil {
		return nil
	}
	zh := err.Error()
	en, ok := english[zh]
	if !ok {
		zh = "操作失败，请检查设置后重试"
		en = "Operation failed. Check your settings and try again."
	}
	if locale == "en" {
		return &publicError{en, err}
	}
	return &publicError{zh, err}
}

var english = map[string]string{
	"请输入有效的连接名称、主机和用户名，首尾不能包含空格":              "Enter a valid connection name, host and username without leading or trailing spaces.",
	"每个连接最多指定 128 个数据库":                       "A connection can specify up to 128 databases.",
	"数据库名无效或重复，请检查名称和分隔符":                     "Invalid or duplicate database name. Check the names and separators.",
	"请先调用 list_databases，再用 database 指定一个数据库": "Call list_databases, then specify one database using the database argument.",
	"数据库名无效或不在此连接的范围内":                        "The database name is invalid or outside this connection’s scope.",
	"MySQL 的 schema 必须与 database 一致":          "For MySQL, schema must match database.",
	"无法进入 PostgreSQL 默认库，请指定一个有权连接的数据库":       "Could not open a PostgreSQL discovery database. Specify a database the account can connect to.",
	"本地 MCP 检测失败，请检查程序位置和执行权限":                "Local MCP check failed. Check the app location and execution permissions.",
	// Connection editor
	"仅支持 MySQL 和 PostgreSQL":         "Only MySQL and PostgreSQL are supported.",
	"连接名称最长 64 个字符":                  "Use 64 characters or fewer for the connection name.",
	"主机只能填写域名或 IP 地址，端口请单独填写":        "Enter a hostname or IP address only. Enter the port separately.",
	"端口范围为 1–65535":                  "Enter a port between 1 and 65535.",
	"超时范围为 1–120 秒，行数限制为 1–5000":     "Set a timeout of 1–120 seconds and a row limit of 1–5000.",
	"密码不能包含空字符或超过 2048 字节":           "Passwords cannot contain null characters or exceed 2048 bytes.",
	"请输入数据库密码":                       "Enter the database password.",
	"该连接名称已存在，请换一个名称":                "A connection with this name already exists. Choose a different name.",
	"更改主机、端口、类型、用户名或关闭 TLS 后请重新输入密码": "Re-enter the password after changing the host, port, engine or username, or disabling TLS.",

	// SSH transport and local key files
	"请输入有效的 SSH 主机和端口":                      "Enter a valid SSH host and port.",
	"请输入有效的 SSH 用户名":                        "Enter a valid SSH username.",
	"请选择本机 SSH 私钥文件或输入绝对路径":                 "Choose a local SSH private key or enter its absolute path.",
	"使用 SSH 密码登录时请清空私钥路径":                   "Clear the private key path to use SSH password authentication.",
	"请选择 SSH 私钥或密码登录":                       "Select SSH private key or password authentication.",
	"请核对并确认 SSH 主机的 SHA256 指纹":              "Verify and confirm the SSH host’s SHA256 fingerprint.",
	"请输入 SSH 密码":                            "Enter the SSH password.",
	"更改 SSH 设置后请重新输入数据库密码":                  "Re-enter the database password after changing SSH settings.",
	"SSH 密码或私钥口令不能包含空字符或超过 2048 字节":         "The SSH password or passphrase cannot contain null characters or exceed 2048 bytes.",
	"数据库密码与 SSH 凭据合计过长，无法保存到 Windows 凭据管理器": "The combined credentials are too large for Windows Credential Manager.",
	"无法连接 SSH 服务器，请检查地址、端口及网络":              "Cannot reach the SSH server. Check the host, port and network.",
	"无法读取 SSH 私钥，请选择不超过 1 MB 的普通文件":         "Cannot read the SSH private key. Choose a regular file up to 1 MB.",
	"SSH 私钥格式不受支持或口令不正确":                    "Unsupported SSH key format or incorrect passphrase.",
	"SSH 主机密钥指纹不匹配，请核实服务器身份":                "SSH host key mismatch. Verify the server’s identity.",
	"SSH 认证失败，请检查用户名、密码或私钥":                 "SSH authentication failed. Check the username, password or private key.",
	"SSH 转发失败，请检查数据库地址、端口及转发权限":             "SSH forwarding failed. Check the database address, port and forwarding permissions.",

	// Local storage and credentials
	"当前进程无法显示钥匙串授权提示，请在 DB Bridge 的连接列表中测试后重试":                  "The current process cannot show the Keychain prompt. Test the saved connection in DB Bridge, then try again.",
	"钥匙串授权失败，请在 DB Bridge 的连接列表中测试并核对授权":                        "Keychain authorization failed. Test the saved connection in DB Bridge and review the authorization prompt.",
	"已取消钥匙串授权，请重试":                                              "Keychain authorization was canceled. Try again.",
	"macOS 钥匙串服务不可用，请检查登录会话后重试":                                 "macOS Keychain is unavailable. Check your login session and try again.",
	"macOS 无法验证应用身份，请核对安装来源和客户端路径，完全退出 DB Bridge 与 AI 客户端后重新打开": "macOS could not verify the app identity. Check the installation source and the client’s configured path, then quit and reopen DB Bridge and your AI client.",
	"应用缺少钥匙串访问权限，请检查应用签名和权限配置":                                  "The app lacks Keychain access. Check its code signature and entitlements.",
	"macOS 钥匙串操作失败，请稍后重试":                                       "The macOS Keychain operation failed. Try again later.",
	"无效的语言选项":                      "Invalid language selection.",
	"无法保存语言设置，请稍后重试":               "Cannot save your language preference. Try again later.",
	"连接不存在或未开放给 AI，请在桌面端检查":        "This connection is unavailable or disabled for AI. Check the desktop app.",
	"本地配置读写失败，请检查目录权限或稍后重试":        "Cannot access local settings. Check folder permissions or try again later.",
	"连接信息与系统凭据不匹配，请重新输入密码并保存":      "The connection no longer matches the stored credentials. Re-enter the password and save.",
	"系统凭据与本地配置未同步，请重新输入密码并保存":      "Stored credentials and local settings are out of sync. Re-enter the password and save.",
	"未找到密码，请在桌面端重新输入并保存":           "No saved password found. Re-enter it in the desktop app and save.",
	"无法访问系统凭据库，请解锁钥匙串或启动系统凭据服务后重试": "Cannot access the system credential store. Unlock the keychain or start the credential service and try again.",

	// Desktop project links
	"不支持的项目页面":           "Unsupported project page.",
	"无法在默认浏览器中打开 GitHub": "Could not open GitHub in the default browser.",

	// MCP process lifetime
	"DB Bridge 程序已更换或移动。请完全退出并重新打开启动它的 AI 应用。若在 ChatGPT 中使用 Codex，请退出并重开 ChatGPT": "DB Bridge was replaced or moved. Quit and reopen the AI app that started it. If you use Codex inside ChatGPT, quit and reopen ChatGPT.",
	"无法检查 DB Bridge 程序文件，请确认安装路径并重启 AI 应用":                                        "Cannot check the DB Bridge executable. Verify the installation path and restart your AI app.",

	// MCP client configuration
	"配置中已有不同的 db_bridge 服务，请检查原配置": "A different db_bridge server is already configured. Review the existing settings.",
	"配置文件格式不支持或已损坏，未作修改":           "The configuration file is unsupported or damaged. No changes were made.",
	"无法安全访问配置文件，请检查文件权限、大小和符号链接":   "Cannot safely open the configuration file. Check its permissions, size and symbolic links.",
	"无法保存配置，请检查目录权限和磁盘空间":          "Cannot save the configuration. Check folder permissions and available disk space.",
	"请从本机固定路径启动 DB Bridge":         "Launch DB Bridge from a permanent location on this computer.",
	"此客户端仅支持复制配置或尚未支持":             "Automatic setup is unavailable for this client. Copy the configuration if available.",
	"配置文件已变化，请刷新后再试":               "The configuration file has changed. Refresh and try again.",
	"当前并发请求过多，请稍后再试":               "Too many requests are running. Try again shortly.",

	// Query policy
	"表名或模式名无效":  "Invalid table or schema name.",
	"请指定表名":     "Enter a table name.",
	"不支持的数据库操作": "Unsupported database operation.",
	"只支持单条 SQL，请移除注释、转义反斜杠、变量或多余分号":  "Send a single SQL statement without comments, backslash escapes, variables or extra semicolons.",
	"该 SQL 包含不允许的操作或函数，请使用普通查询":      "This SQL statement uses a restricted operation or function. Try a simpler query.",
	"只读模式仅允许 SELECT 查询":              "Read-only mode only allows SELECT queries.",
	"SQL 必须是有效的 UTF-8，长度不超过 100 KiB": "SQL must be valid UTF-8 and no larger than 100 KiB.",

	// Driver errors and results
	"此连接未开放给 AI":                    "AI access is disabled for this connection.",
	"提交未确认，请核对数据后再操作，勿自动重试":         "Commit status unknown. Verify the data before proceeding. Do not retry automatically.",
	"连接信息无效，请检查主机、端口、数据库、账号和密码":     "Invalid connection settings. Check the host, port, database, username and password.",
	"为防止连接被重定向，请移除进程环境中的 PGSERVICE": "Unset PGSERVICE in the process environment to prevent connection redirection.",
	"请求已取消":   "Request canceled.",
	"连接或查询超时": "The connection or query timed out.",
	"TLS 验证失败，请检查服务端证书、主机名和系统信任设置": "TLS verification failed. Check the server certificate, hostname and system trust settings.",
	"无法连接数据库，请检查地址、端口及网络":          "Cannot connect to the database. Check the host, port and network.",
	"认证失败，请检查账号、密码和数据库访问策略":        "Authentication failed. Check the username, password and database access policy.",
	"目标数据库不存在或不可访问":                "The database does not exist or is inaccessible.",
	"权限不足或数据库只读":                   "Insufficient permissions or the database is read-only.",
	"找不到表或视图，请先列出可用表并检查模式名":        "Table or view not found. List the available tables and check the schema name.",
	"找不到字段，请先查看表结构":                "Column not found. Check the table definition.",
	"SQL 语法错误，请检查数据库方言":            "SQL syntax error. Check the database dialect.",
	"查询超时或已取消":                     "The query timed out or was canceled.",
	"写入违反数据约束":                     "The write violates a data constraint.",
	"数据库操作失败，请检查连接、TLS 设置、权限和 SQL": "Database operation failed. Check the connection, TLS settings, permissions and SQL.",
}
