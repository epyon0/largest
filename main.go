package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"time"
)

var quiet bool
var procTime bool
var verbose bool
var vverbose bool
var dirs []string
var outFile string
var threshold int64 = 1024 * 1024 * 1024 * 1
var filesBySize = make(map[int64][]string)

func Er(err error) {
	var now = time.Now()
	pc, file, line, ok := runtime.Caller(1)

	if !ok {
		log.Fatal("error getting caller function\n")
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "%s", fmt.Sprintf("%02d:%02d:%02d.%04d | %v | %s:%d | ERROR: %v\n", now.Hour(), now.Minute(), now.Second(), now.Nanosecond()/1000000, runtime.FuncForPC(pc).Name(), path.Base(file), line, err))
		os.Exit(2)
	}
}

func Verbose(text string, enabled ...bool) {
	now := time.Now()
	if len(enabled) > 0 && enabled[0] {
		pc, file, line, ok := runtime.Caller(1)

		if !ok {
			Er(fmt.Errorf("error getting caller function\n"))
		}

		fmt.Fprintf(os.Stderr, "%s", fmt.Sprintf("%02d:%02d:%02d.%04d | %v | %s:%d | VERBOSE: %v\n", now.Hour(), now.Minute(), now.Second(), now.Nanosecond()/1000000, runtime.FuncForPC(pc).Name(), path.Base(file), line, text))
	}
}

func HumanizeBytes(number int64) string {
	switch {
	case number >= int64(math.Pow(2, 60)):
		return fmt.Sprintf("%.02f EiB", float64(number)/math.Pow(2, 60))
	case number >= int64(math.Pow(2, 50)):
		return fmt.Sprintf("%.02f PiB", float64(number)/math.Pow(2, 50))
	case number >= int64(math.Pow(2, 40)):
		return fmt.Sprintf("%.02f TiB", float64(number)/math.Pow(2, 40))
	case number >= int64(math.Pow(2, 30)):
		return fmt.Sprintf("%.02f GiB", float64(number)/math.Pow(2, 30))
	case number >= int64(math.Pow(2, 20)):
		return fmt.Sprintf("%.02f MiB", float64(number)/math.Pow(2, 20))
	case number >= int64(math.Pow(2, 10)):
		return fmt.Sprintf("%.02f KiB", float64(number)/math.Pow(2, 10))
	default:
		return fmt.Sprintf("%.02f B", float64(number))
	}
}

func walkDir(path string) {
	info, err := os.Stat(path)
	if err != nil {
		Verbose(fmt.Sprintf("error getting info for %s: %v\n", path, err), vverbose)
		return
	}

	fileMode := info.Mode()

	switch {
	case fileMode.IsDir():
		Verbose(fmt.Sprintf("Object is DIRECTORY: %s", path), vverbose)
		entries, err := os.ReadDir(path)
		if err != nil {
			Verbose(fmt.Sprintf("error directroy [%s] (%v)", path, err), vverbose)
		}
		for _, entry := range entries {
			walkDir(filepath.Join(path, entry.Name()))
		}
	case fileMode.IsRegular() && info.Size() >= threshold:
		Verbose(fmt.Sprintf("Object is FILE: %s    SIZE: %s  [%d B]", path, HumanizeBytes(info.Size()), info.Size()), vverbose)

		if _, exists := filesBySize[info.Size()]; exists {
			filesBySize[info.Size()] = append(filesBySize[info.Size()], path)
		} else {
			filesBySize[info.Size()] = []string{path}
		}
	case fileMode&os.ModeNamedPipe != 0:
		Verbose(fmt.Sprintf("Object is NAMED PIPE: %s", path), vverbose)
	case fileMode&os.ModeSocket != 0:
		Verbose(fmt.Sprintf("Object is SOCKET: %s", path), vverbose)
	case fileMode&os.ModeSymlink != 0:
		Verbose(fmt.Sprintf("Object is SYMBOLIC LINK: %s", path), vverbose)
	default:
		Verbose(fmt.Sprintf("Object is UNKNOWN: %s", path), vverbose)
	}

}

func main() {
	var args []string = os.Args[1:]

	for i := 0; i < len(args); i++ {
		var arg string = args[i]

		if arg == "-h" || arg == "--help" {
			fmt.Fprintf(os.Stdout, "\n\n%s -- Find largest files in a given directory or directories.\n\n", os.Args[0])
			fmt.Fprintf(os.Stdout, " -h | --help                    Print this help message\n")
			fmt.Fprintf(os.Stdout, " -v | --verbose                 Verbose output\n")
			fmt.Fprintf(os.Stdout, "-vv | --vverbose                Very verbose output\n")
			fmt.Fprintf(os.Stdout, " -q | --quiet                   Supress output\n")
			fmt.Fprintf(os.Stdout, " -t | --time                    Show processing time\n")
			fmt.Fprintf(os.Stdout, "(-d | --dir) <DIR1> <DIR2> ...  Directories to search\n")
			fmt.Fprintf(os.Stdout, "(-o | -- output)  <FILE.CSV>    Output data to CSV file\n")
			fmt.Fprintf(os.Stdout, "(-s | --size) <INT64>           Check for files above or eqaul to this size in bytes.\n")
			fmt.Fprintf(os.Stdout, "                                Default: %s  [%d B]\n", HumanizeBytes(threshold), threshold)

			fmt.Fprintf(os.Stdout, "\n")
			os.Exit(0)
		}

		if arg == "=v" || arg == "--verbose" {
			verbose = true
			Verbose("Verbose enabled", verbose)
		}

		if arg == "-vv" || arg == "--vverbose" {
			verbose = true
			vverbose = true
			Verbose("Very verbose enabled", vverbose)
		}
	}

	for i := 0; i < len(args); i++ {
		var arg string = args[i]

		Verbose(fmt.Sprintf("Processing argument: [%s]", arg), vverbose)

		if arg == "-d" || arg == "--dir" {
			if i+1 < len(args) {
				for j := i + 1; j < len(args); j++ {
					info, err := os.Stat(args[j])
					if err != nil {
						Verbose(fmt.Sprintf("Invalid directory: [%s]", args[j]), verbose)
					} else if info.IsDir() {
						Verbose(fmt.Sprintf("Adding directory to queue: [%s]", args[j]), vverbose)
						dirs = append(dirs, args[j])
					} else {
						Verbose(fmt.Sprintf("Not a directory: [%s]", args[j]), verbose)
					}
				}
			}
		}

		if arg == "-o" || arg == "--output" {
			if i+1 < len(args) {
				outFile = args[i+1]
				i = i + 1
				continue
			}
		}

		if arg == "-s" || arg == "--size" {
			if i+1 < len(args) {
				num, err := strconv.ParseInt(args[i+1], 10, 64)
				Er(err)
				threshold = num
				i = i + 1
				continue
			}
		}

		if arg == "-q" || arg == "--quiet" {
			quiet = true
		}

		if arg == "-t" || arg == "--time" {
			procTime = true
		}
	}

	start := time.Now()

	for _, dir := range dirs {
		walkDir(dir)
	}

	stop := time.Now()
	deltaT := stop.Sub(start)

	if outFile != "" {
		fh, err := os.OpenFile(outFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
		if err != nil {
			Verbose(fmt.Sprintf("error opening/creating/writing file: %s  [%v]", outFile, err), verbose)
		} else {
			_, err = fh.WriteString("FILESIZE (B),HUMAN READABLE SIZE,FILENAME\n")
			Er(err)
		}
		defer fh.Close()
	}

	for k, v := range filesBySize {
		size := k
		files := v
		if !quiet {
			fmt.Fprintf(os.Stdout, "[%s]  %d B\n", HumanizeBytes(size), size)
		}
		for _, file := range files {
			if outFile != "" {
				fh, err := os.OpenFile(outFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
				if err != nil {
					Verbose(fmt.Sprintf("error opening/creating/writing file: %s  [%v]", outFile, err), verbose)
				} else {
					_, err = fh.WriteString(fmt.Sprintf("%d,%s,%s\n", size, HumanizeBytes(size), file))
					Er(err)
				}
				defer fh.Close()
			}
			if !quiet {
				fmt.Fprintf(os.Stdout, "  %s\n", file)
			}
		}
	}

	if procTime {
		fmt.Fprintf(os.Stderr, "\n\nTotal elapsed time: %.3f s\n\n", deltaT.Seconds())
	}
}
