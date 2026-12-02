package utils

import (
	"fmt"
	"log"
	"os"
	"regexp"
	"time"

	"github.com/brian1917/illumioapi"
	"github.com/spf13/viper"
)

// Logger is the global logger for Workloader
var Logger log.Logger
var logFile string

// LogFileFlag is the value of an explicitly passed --log-file flag. Blank means the flag was not passed.
var LogFileFlag string

func redactApiCreds(input string) string {
	// Compile the regular expression.
	// "--api-user " followed by \S* (zero or more non-whitespace characters).
	re := regexp.MustCompile(`--api-user \S*`)

	s := re.ReplaceAllString(input, "--api-user <redacted>")

	re = regexp.MustCompile(`--api-secret \S*`)

	s = re.ReplaceAllString(s, "--api-secret <redacted>")

	re = regexp.MustCompile(`--pwd \S*`)

	s = re.ReplaceAllString(s, "--pwd <redacted>")

	re = regexp.MustCompile(`--email \S*`)

	// Replace all occurrences in the string with the redacted version.
	return re.ReplaceAllString(s, "--email <redacted>")
}

func SetUpLogging() {

	// Precedence: --log-file flag, then WORKLOADER_LOG env var, then default.
	// The flag is passed via LogFileFlag rather than viper because viper values are written back to pce.yaml,
	// which would make a one-time --log-file permanent and let stale log_file entries override the env var.
	logFile = LogFileFlag
	if logFile == "" {
		logFile = os.Getenv("WORKLOADER_LOG")
	}
	if logFile == "" {
		logFile = "workloader.log"
	}
	f, err := os.OpenFile(logFile, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0755)
	if err != nil {
		log.Fatal(err)
	}
	Logger.SetOutput(f)

}

// errorOutput returns the writer for console error messages. Defaults to stdout unless
// error_output is set to stderr in pce.yaml (via workloader settings --error-output).
func errorOutput() *os.File {
	if viper.GetString("error_output") == "stderr" {
		return os.Stderr
	}
	return os.Stdout
}

// LogError writes the error the workloader.log and always prints an error to stdout (or stderr if error_output is set to stderr).
func LogError(msg string) {

	Logger.SetPrefix(time.Now().Format("2006-01-02 15:04:05 "))
	fmt.Fprintf(errorOutput(), "%s [ERROR] - %s see workloader.log for potentially more information.\r\n", time.Now().Format("2006-01-02 15:04:05 "), msg)
	if viper.GetBool("continue_on_error") || viper.GetString("continue_on_error_default") == "continue" {
		Logger.Printf("[ERROR] - %s\r\n", msg)
	} else {
		Logger.Fatalf("[ERROR] - %s\r\n", msg)
	}
}

// LogErrorf uses string formatting to write to log to workloader.log and always prints msg to stdout.
func LogErrorf(format string, a ...any) {
	LogError(fmt.Sprintf(format, a...))
}

// LogErrorfCode a custom exitCode and uses string formatting to write to log to workloader.log and always prints msg to stdout.
func LogErrorfCode(exitCode int, format string, a ...any) {
	Logger.SetPrefix(time.Now().Format("2006-01-02 15:04:05 "))
	fmt.Fprintf(errorOutput(), "%s [ERROR] - %s see workloader.log for potentially more information.\r\n", time.Now().Format("2006-01-02 15:04:05 "), fmt.Sprintf(format, a...))
	Logger.Printf("[ERROR] - %s\r\n", fmt.Sprintf(format, a...))
	if viper.GetBool("continue_on_error") || viper.GetString("continue_on_error_default") == "continue" {
		return
	}
	os.Exit(exitCode)
}

// LogWarning writes the log to workloader.log and optionally prints msg to stdout.
func LogWarning(msg string, stdout bool) {
	Logger.SetPrefix(time.Now().Format("2006-01-02 15:04:05 "))
	if stdout {
		fmt.Printf("%s [WARNING] - %s\r\n", time.Now().Format("2006-01-02 15:04:05 "), msg)
	}
	Logger.Printf("[WARNING] - %s\r\n", msg)
}

// LogWarningf uses string formatting to write to log to workloader.log and optionally prints msg to stdout.
func LogWarningf(stdout bool, format string, a ...any) {
	LogWarning(fmt.Sprintf(format, a...), stdout)
}

// LogInfo writes the log to workloader.log and optionally prints msg to stdout.
func LogInfo(msg string, stdout bool) {
	Logger.SetPrefix(time.Now().Format("2006-01-02 15:04:05 "))
	if stdout {
		fmt.Printf("%s [INFO] - %s\r\n", time.Now().Format("2006-01-02 15:04:05 "), msg)
	}
	Logger.Printf("[INFO] - %s\r\n", msg)
}

// LogInfof uses string formatting to write to log to workloader.log and optionally prints msg to stdout.
func LogInfof(stdout bool, format string, a ...any) {
	LogInfo(fmt.Sprintf(format, a...), stdout)
}

// LogDebug writes the log to workloader.log only if debug flag is set and never prints to stdout.
// Debug logic is not required in code.
func LogDebug(msg string) {

	// Get the debug value from viper
	debug := viper.GetBool("debug")

	if debug {
		Logger.SetPrefix(time.Now().Format("2006-01-02 15:04:05 "))
		Logger.Printf("[DEBUG] - %s\r\n", msg)
	}
}

// LogAPIResp will log the HTTP Requset, Request Header, Response Status Code, and Response Body
// The callType should be the name of call: GetAllLabels, GetAllWorkloads, etc. This is just for logging purposes and any string will be accepted.
// The log type will be DEBUG.
// This call will not do anything if the debug flag isn't set. A debug conditional is not required in app code.
func LogAPIResp(callType string, apiResp illumioapi.APIResponse) {

	// If we have a bad API response, set the debug to true
	if apiResp.StatusCode > 299 {
		viper.Set("debug", true)
	}

	if apiResp.Request != nil {
		LogInfof(true, "%s http request: %s %v", callType, apiResp.Request.Method, apiResp.Request.URL)
		LogInfof(true, "%s request body: %s", callType, apiResp.ReqBody)
	}
	LogInfo(fmt.Sprintf("%s status code: %d", callType, apiResp.StatusCode), false)
	if viper.GetBool("verbose") || apiResp.StatusCode > 299 {
		LogDebug(fmt.Sprintf("%s response body: %s", callType, apiResp.RespBody))
	}

	for _, w := range apiResp.Warnings {
		LogWarning(w, true)
	}
}

func LogMultiAPIResp(APIResps map[string]illumioapi.APIResponse) {
	for k, v := range APIResps {
		LogAPIResp(k, v)
	}
}

// LogStartCommand is used at the beginning of each command
func LogStartCommand(fullCommand string) {
	Logger.Println("-----------------------------------------------------------------------------")
	LogInfo(fmt.Sprintf("workloader version %s", GetVersion()), false)
	commandName := os.Args[1]
	LogInfo(fmt.Sprintf("started %s", commandName), false)
	LogInfof(false, "full command: %s", redactApiCreds(fullCommand))
	if pceName := viper.GetString("target_pce"); pceName != "" {
		LogInfo(fmt.Sprintf("using %s pce%s", pceName, pceVersionSuffix(pceName)), false)
	} else if pceName := viper.GetString("default_pce_name"); pceName != "" {
		LogInfo(fmt.Sprintf("using default pce - %s%s", pceName, pceVersionSuffix(pceName)), false)
	}
}

// pceVersionSuffix returns " - <version>" if a version is stored for the pce, otherwise an empty string
func pceVersionSuffix(pceName string) string {
	if version := viper.GetString(pceName + ".pce_version"); version != "" {
		return " - " + version
	}
	return ""
}

// LogEndCommand is used at the end of each command
func LogEndCommand(commandName string) {
	stdOut := true
	if commandName == "get-pk" {
		stdOut = false
	}
	LogInfo(fmt.Sprintf("%s completed", commandName), stdOut)
}

// Replaces a blank string with <empty>
func LogBlankValue(val string) string {
	if val == "" {
		return "<empty>"
	}
	return val
}
