package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// Build variables - set by ldflags during build
var (
	version   = "dev"
	commit    = "unknown"
	buildTime = "unknown"
	goVersion = "unknown"
)

// GetVersionInfo returns the current version and commit information
func GetVersionInfo() (string, string) {
	return version, commit
}

// Config struct for application configuration
type Config struct {
	MemorySize           int           `mapstructure:"memory-size"`
	UpdateInterval       time.Duration `mapstructure:"update-interval"`
	LogBuffer            int           `mapstructure:"log-buffer"`
	TestMode             bool          `mapstructure:"test-mode"`
	ConfigFile           string        `mapstructure:"config"`
	AIProvider           string        `mapstructure:"ai-provider"`
	AIModel              string        `mapstructure:"ai-model"`
	Files                []string      `mapstructure:"files"`
	Follow               bool          `mapstructure:"follow"`
	OTLPEnabled          bool          `mapstructure:"otlp-enabled"`
	OTLPGRPCPort         int           `mapstructure:"otlp-grpc-port"`
	OTLPHTTPPort         int           `mapstructure:"otlp-http-port"`
	VmlogsURL            string        `mapstructure:"vmlogs-url"`
	VmlogsUser           string        `mapstructure:"vmlogs-user"`
	VmlogsPassword       string        `mapstructure:"vmlogs-password"`
	VmlogsQuery          string        `mapstructure:"vmlogs-query"`
	K8sEnabled           bool          `mapstructure:"k8s-enabled"`
	K8sKubeconfig        string        `mapstructure:"k8s-kubeconfig"`
	K8sContext           string        `mapstructure:"k8s-context"`
	K8sNamespaces        []string      `mapstructure:"k8s-namespaces"`
	K8sSelector          string        `mapstructure:"k8s-selector"`
	K8sSince             int64         `mapstructure:"k8s-since"`
	K8sTailLines         int64         `mapstructure:"k8s-tail-lines"`
	Skin                 string        `mapstructure:"skin"`
	StopWords            []string      `mapstructure:"stop-words"`
	Format               string        `mapstructure:"format"`
	DisableVersionCheck  bool          `mapstructure:"disable-version-check"`
	ReverseScrollWheel   bool          `mapstructure:"reverse-scroll-wheel"`
	UseLogTime           bool          `mapstructure:"use-log-time"`
	HideChatPane         bool          `mapstructure:"hide-chat-pane"`

	// Web dashboard (Dstl8 Lite)
	WebPort     int  `mapstructure:"web-port"`
	WebDisabled bool `mapstructure:"web-disabled"`
}

var (
	cfg     Config
	cfgFile string
	rootCmd = &cobra.Command{
		Use:   "gonzo",
		Short: "Real-time log analysis terminal UI",
		Long: `Gonzo - A powerful, real-time log analysis terminal UI inspired by k9s.
		
Analyze log streams with beautiful charts, AI-powered insights, and advanced filtering - all from your terminal.

Supports OTLP (OpenTelemetry) format natively, with automatic detection of JSON, logfmt, and plain text logs.`,
		Example: `  # Analyze logs from stdin
  cat application.log | gonzo
  
  # Read logs directly from files
  gonzo -f application.log -f error.log
  
  # Follow log files in real-time (like tail -f)
  gonzo -f /var/log/app.log --follow
  
  # Use glob patterns to read multiple files
  gonzo -f "/var/log/*.log" --follow
  
  # Stream logs from kubectl
  kubectl logs -f deployment/my-app | gonzo

  # Stream logs directly from Kubernetes
  gonzo --k8s-enabled

  # Stream logs from specific namespaces
  gonzo --k8s-enabled --k8s-namespaces=default,production

  # Stream logs with label selector
  gonzo --k8s-enabled --k8s-selector="app=myapp,env=prod"

  # With custom settings
  gonzo -f logs.json --update-interval=2s --log-buffer=2000
  
  # With AI analysis (auto-selects best model)
  export OPENAI_API_KEY=sk-your-key-here
  gonzo -f application.log --ai-model="gpt-4"
  
  # With local AI server (auto-selects available model)
  export OPENAI_API_BASE="http://127.0.0.1:1234/v1"
  export OPENAI_API_KEY="local-key"
  gonzo -f logs.json --follow
  
  # With OTLP listener (both gRPC and HTTP)
  gonzo --otlp-enabled
  
  # With custom ports
  gonzo --otlp-enabled --otlp-grpc-port=4317 --otlp-http-port=4318
  
  # Stream logs from Victoria Logs
  gonzo --vmlogs-url="http://localhost:9428" --vmlogs-query="*"
  
  # With authentication and custom query
  gonzo --vmlogs-url="https://vmlogs.example.com" --vmlogs-user="myuser" --vmlogs-password="mypass" --vmlogs-query='level:error'
  
  # Using environment variables for authentication
  export GONZO_VMLOGS_USER="myuser"
  export GONZO_VMLOGS_PASSWORD="mypass"  
  gonzo --vmlogs-url="https://vmlogs.example.com" --vmlogs-query='service:"myapp"'

  # Using a custom color scheme/skin
  gonzo --skin=dracula

  # Or via environment variable
  export GONZO_SKIN=monokai
  gonzo -f application.log

  # Using a custom log format
  gonzo --format=nodejs -f app.log

  # Use built-in formats explicitly
  gonzo --format=json -f structured.log
  gonzo --format=text -f plain.log`,
		RunE: runApp,
	}

	versionCmd = &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Long:  `Print detailed version information about Gonzo.`,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("Gonzo - Log Analysis TUI\n")
			fmt.Printf("  Version:    %s\n", version)
			fmt.Printf("  Commit:     %s\n", commit)
			fmt.Printf("  Built:      %s\n", buildTime)
			fmt.Printf("  Go version: %s\n", goVersion)
		},
	}
)

func init() {
	cobra.OnInitialize(initConfig)

	// Root command flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.config/gonzo/config.yml)")
	rootCmd.Flags().IntP("memory-size", "m", 10000, "Maximum number of entries to keep in memory")
	rootCmd.Flags().DurationP("update-interval", "u", 1*time.Second, "Dashboard update interval")
	rootCmd.Flags().IntP("log-buffer", "b", 1000, "Maximum log buffer size")
	rootCmd.Flags().BoolP("test-mode", "t", false, "Run in test mode (works without TTY)")
	rootCmd.Flags().BoolP("version", "v", false, "Print version information")
	rootCmd.Flags().String("ai-provider", "", "AI provider to use: 'openai' (default, requires OPENAI_API_KEY), 'claude-code' (requires claude CLI)")
	rootCmd.Flags().String("ai-model", "", "AI model to use for log analysis (auto-selects best available if not specified)")
	rootCmd.Flags().StringSliceP("file", "f", []string{}, "Files or file globs to read logs from (can specify multiple)")
	rootCmd.Flags().Bool("follow", false, "Follow log files like 'tail -f' (watch for new lines in real-time)")
	rootCmd.Flags().Bool("otlp-enabled", false, "Enable OTLP listener to receive logs via OpenTelemetry protocol (gRPC and HTTP)")
	rootCmd.Flags().Int("otlp-grpc-port", 4317, "Port for OTLP gRPC listener (default: 4317)")
	rootCmd.Flags().Int("otlp-http-port", 4318, "Port for OTLP HTTP listener (default: 4318)")
	rootCmd.Flags().String("vmlogs-url", "", "Victoria Logs URL endpoint for streaming logs (e.g., http://localhost:9428)")
	rootCmd.Flags().String("vmlogs-user", "", "Victoria Logs basic auth username (can also use GONZO_VMLOGS_USER env var)")
	rootCmd.Flags().String("vmlogs-password", "", "Victoria Logs basic auth password (can also use GONZO_VMLOGS_PASSWORD env var)")
	rootCmd.Flags().String("vmlogs-query", "*", "Victoria Logs query (LogsQL) to use for streaming (default: '*' for all logs)")
	rootCmd.Flags().Bool("k8s-enabled", false, "Enable Kubernetes log streaming from pods")
	rootCmd.Flags().String("k8s-kubeconfig", "", "Path to kubeconfig file (default: $KUBECONFIG or ~/.kube/config)")
	rootCmd.Flags().String("k8s-context", "", "Kubernetes context to use (default: current context)")
	rootCmd.Flags().StringSlice("k8s-namespaces", []string{}, "Kubernetes namespaces to watch (default: all namespaces)")
	rootCmd.Flags().String("k8s-selector", "", "Label selector to filter pods (e.g., 'app=myapp,env=prod')")
	rootCmd.Flags().Int64("k8s-since", 0, "Only show logs newer than this many seconds (default: 0 = all)")
	rootCmd.Flags().Int64("k8s-tail-lines", 10, "Lines of recent logs to show initially per pod (default: 10, use -1 for all)")
	rootCmd.Flags().StringP("skin", "s", "default", "Color scheme/skin to use (default, a built-in skin, or name of a skin file in ~/.config/gonzo/skins/)")
	rootCmd.Flags().StringSlice("stop-words", []string{}, "Additional stop words to filter out from analysis (adds to built-in list)")
	rootCmd.Flags().String("format", "", "Log format to use (auto-detect if not specified). Can be: otlp, json, text, or a custom format name from ~/.config/gonzo/formats/")
	rootCmd.Flags().Bool("disable-version-check", false, "Disable automatic version checking on startup")
	rootCmd.Flags().Bool("reverse-scroll-wheel", false, "Reverse scroll wheel direction (natural scrolling)")
	rootCmd.Flags().Bool("use-log-time", false, "Use original log timestamps instead of receive time for heatmap and display (falls back to receive time if log has no timestamp)")
	rootCmd.Flags().Bool("hide-chat-pane", false, "Hide the AI chat pane in the log detail modal (press 'x' in modal to toggle)")

	// Dstl8 Lite web dashboard flags
	rootCmd.Flags().Int("web-port", 5718, "Port for the Dstl8 Lite web dashboard")
	rootCmd.Flags().Bool("web-disabled", false, "Disable the web dashboard")

	// Bind flags to viper
	viper.BindPFlag("memory-size", rootCmd.Flags().Lookup("memory-size"))
	viper.BindPFlag("update-interval", rootCmd.Flags().Lookup("update-interval"))
	viper.BindPFlag("log-buffer", rootCmd.Flags().Lookup("log-buffer"))
	viper.BindPFlag("test-mode", rootCmd.Flags().Lookup("test-mode"))
	viper.BindPFlag("ai-provider", rootCmd.Flags().Lookup("ai-provider"))
	viper.BindPFlag("ai-model", rootCmd.Flags().Lookup("ai-model"))
	viper.BindPFlag("files", rootCmd.Flags().Lookup("file"))
	viper.BindPFlag("follow", rootCmd.Flags().Lookup("follow"))
	viper.BindPFlag("otlp-enabled", rootCmd.Flags().Lookup("otlp-enabled"))
	viper.BindPFlag("otlp-grpc-port", rootCmd.Flags().Lookup("otlp-grpc-port"))
	viper.BindPFlag("otlp-http-port", rootCmd.Flags().Lookup("otlp-http-port"))
	viper.BindPFlag("vmlogs-url", rootCmd.Flags().Lookup("vmlogs-url"))
	viper.BindPFlag("vmlogs-user", rootCmd.Flags().Lookup("vmlogs-user"))
	viper.BindPFlag("vmlogs-password", rootCmd.Flags().Lookup("vmlogs-password"))
	viper.BindPFlag("vmlogs-query", rootCmd.Flags().Lookup("vmlogs-query"))
	viper.BindPFlag("k8s-enabled", rootCmd.Flags().Lookup("k8s-enabled"))
	viper.BindPFlag("k8s-kubeconfig", rootCmd.Flags().Lookup("k8s-kubeconfig"))
	viper.BindPFlag("k8s-context", rootCmd.Flags().Lookup("k8s-context"))
	viper.BindPFlag("k8s-namespaces", rootCmd.Flags().Lookup("k8s-namespaces"))
	viper.BindPFlag("k8s-selector", rootCmd.Flags().Lookup("k8s-selector"))
	viper.BindPFlag("k8s-since", rootCmd.Flags().Lookup("k8s-since"))
	viper.BindPFlag("k8s-tail-lines", rootCmd.Flags().Lookup("k8s-tail-lines"))
	viper.BindPFlag("skin", rootCmd.Flags().Lookup("skin"))
	viper.BindPFlag("stop-words", rootCmd.Flags().Lookup("stop-words"))
	viper.BindPFlag("format", rootCmd.Flags().Lookup("format"))
	viper.BindPFlag("disable-version-check", rootCmd.Flags().Lookup("disable-version-check"))
	viper.BindPFlag("reverse-scroll-wheel", rootCmd.Flags().Lookup("reverse-scroll-wheel"))
	viper.BindPFlag("use-log-time", rootCmd.Flags().Lookup("use-log-time"))
	viper.BindPFlag("hide-chat-pane", rootCmd.Flags().Lookup("hide-chat-pane"))
	viper.BindPFlag("web-port", rootCmd.Flags().Lookup("web-port"))
	viper.BindPFlag("web-disabled", rootCmd.Flags().Lookup("web-disabled"))
	// Add version command
	rootCmd.AddCommand(versionCmd)
}

func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag
		viper.SetConfigFile(cfgFile)
	} else {
		// Find XDG config directory
		home, err := os.UserHomeDir()
		if err != nil {
			log.Printf("Error finding home directory: %v", err)
		} else {
			configDir := home + "/.config/gonzo"
			viper.AddConfigPath(configDir)
			viper.SetConfigType("yaml")
			viper.SetConfigName("config")
		}
	}

	// Support environment variables
	viper.SetEnvPrefix("GONZO")
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))

	// Read config file if it exists
	if err := viper.ReadInConfig(); err == nil {
		log.Printf("Using config file: %s", viper.ConfigFileUsed())
	}

	// Unmarshal config
	if err := viper.Unmarshal(&cfg); err != nil {
		log.Fatalf("Unable to decode config: %v", err)
	}
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
