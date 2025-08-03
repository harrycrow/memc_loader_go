package main

import (
	"bufio"
	"compress/gzip"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"google.golang.org/protobuf/proto"

	pb "memc_loader_go/memc_loader_go/appsinstalled"
)

const NORMAL_ERR_RATE = 0.01

type AppsInstalled struct {
	DevType string
	DevID   string
	Lat     float64
	Lon     float64
	Apps    []int32
}

type Options struct {
	Test      bool
	Log       string
	Dry       bool
	Pattern   string
	IDFA      string
	GAID      string
	ADID      string
	DVID      string
	Processes int
}

func dotRename(path string) error {
	dir := filepath.Dir(path)
	filename := filepath.Base(path)
	newPath := filepath.Join(dir, "."+filename)
	return os.Rename(path, newPath)
}

func insertAppsInstalled(memcAddr string, appsInstalled *AppsInstalled, dryRun bool) bool {
	ua := &pb.UserApps{
		Lat:  appsInstalled.Lat,
		Lon:  appsInstalled.Lon,
		Apps: appsInstalled.Apps,
	}

	key := fmt.Sprintf("%s:%s", appsInstalled.DevType, appsInstalled.DevID)
	packed, err := proto.Marshal(ua)
	if err != nil {
		log.Printf("Cannot serialize UserApps: %v", err)
		return false
	}

	if dryRun {
		log.Printf("DEBUG: %s - %s -> %s", memcAddr, key, ua.String())
		return true
	}

	mc, err := NewMemcacheClient(memcAddr)
	if err != nil {
		log.Printf("Cannot connect to memc %s: %v", memcAddr, err)
		return false
	}
	defer mc.Close()

	err = mc.Set(key, packed)
	if err != nil {
		log.Printf("Cannot write to memc %s: %v", memcAddr, err)
		return false
	}
	return true
}

func parseAppsInstalled(line string) *AppsInstalled {
	parts := strings.Split(strings.TrimSpace(line), "\t")
	if len(parts) < 5 {
		return nil
	}

	devType, devID, latStr, lonStr, rawApps := parts[0], parts[1], parts[2], parts[3], parts[4]

	if devType == "" || devID == "" {
		return nil
	}

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		log.Printf("Invalid geo coords: `%s`", line)
		return nil
	}

	lon, err := strconv.ParseFloat(lonStr, 64)
	if err != nil {
		log.Printf("Invalid geo coords: `%s`", line)
		return nil
	}

	appStrs := strings.Split(rawApps, ",")
	var apps []int32
	for _, appStr := range appStrs {
		appStr = strings.TrimSpace(appStr)
		if appStr == "" {
			continue
		}
		app, err := strconv.Atoi(appStr)
		if err != nil {
			log.Printf("Not all user apps are digits: `%s`", line)
			continue
		}
		apps = append(apps, int32(app))
	}

	return &AppsInstalled{
		DevType: devType,
		DevID:   devID,
		Lat:     lat,
		Lon:     lon,
		Apps:    apps,
	}
}

func worker(lines <-chan string, deviceMemc map[string]string, options *Options, wg *sync.WaitGroup, results chan<- bool) {
	defer wg.Done()
	for line := range lines {
		appsInstalled := parseAppsInstalled(line)
		if appsInstalled == nil {
			results <- false
			continue
		}

		memcAddr, exists := deviceMemc[appsInstalled.DevType]
		if !exists {
			log.Printf("Unknown device type: %s", appsInstalled.DevType)
			results <- false
			continue
		}

		ok := insertAppsInstalled(memcAddr, appsInstalled, options.Dry)
		results <- ok
	}
}

func processFile(filename string, deviceMemc map[string]string, options *Options) {
	log.Printf("Processing %s", filename)

	file, err := os.Open(filename)
	if err != nil {
		log.Printf("Cannot open file %s: %v", filename, err)
		return
	}
	defer file.Close()

	gzReader, err := gzip.NewReader(file)
	if err != nil {
		log.Printf("Cannot create gzip reader for %s: %v", filename, err)
		return
	}
	defer gzReader.Close()

	scanner := bufio.NewScanner(gzReader)

	lines := make(chan string, options.Processes*10)
	results := make(chan bool, options.Processes*10)

	var wg sync.WaitGroup

	for i := 0; i < options.Processes; i++ {
		wg.Add(1)
		go worker(lines, deviceMemc, options, &wg, results)
	}

	go func() {
		defer close(lines)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line != "" {
				lines <- line
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	processed := 0
	errors := 0

	for result := range results {
		if result {
			processed++
		} else {
			errors++
		}
	}

	if processed == 0 {
		log.Printf("No records processed from %s", filename)
		dotRename(filename)
		return
	}

	errRate := float64(errors) / float64(processed)
	if errRate < NORMAL_ERR_RATE {
		log.Printf("Acceptable error rate (%f). Successful load", errRate)
	} else {
		log.Printf("High error rate (%f > %f). Failed load", errRate, NORMAL_ERR_RATE)
	}

	dotRename(filename)
}

func prototest() {
	sample := "idfa\t1rfw452y52g2gq4g\t55.55\t42.42\t1423,43,567,3,7,23\ngaid\t7rfw452y52g2gq4g\t55.55\t42.42\t7423,424"

	for _, line := range strings.Split(sample, "\n") {
		parts := strings.Split(strings.TrimSpace(line), "\t")
		if len(parts) < 5 {
			continue
		}

		_, _, latStr, lonStr, rawApps := parts[0], parts[1], parts[2], parts[3], parts[4]

		lat, _ := strconv.ParseFloat(latStr, 64)
		lon, _ := strconv.ParseFloat(lonStr, 64)

		appStrs := strings.Split(rawApps, ",")
		var apps []int32
		for _, appStr := range appStrs {
			if app, err := strconv.Atoi(strings.TrimSpace(appStr)); err == nil {
				apps = append(apps, int32(app))
			}
		}

		ua := &pb.UserApps{
			Lat:  lat,
			Lon:  lon,
			Apps: apps,
		}

		packed, err := proto.Marshal(ua)
		if err != nil {
			log.Fatalf("Cannot serialize: %v", err)
		}

		unpacked := &pb.UserApps{}
		err = proto.Unmarshal(packed, unpacked)
		if err != nil {
			log.Fatalf("Cannot deserialize: %v", err)
		}

		if !proto.Equal(ua, unpacked) {
			log.Fatalf("Serialization test failed")
		}
	}

	log.Println("Protobuf test passed")
}

func main() {
	options := &Options{}

	flag.BoolVar(&options.Test, "t", false, "Run protobuf test")
	flag.StringVar(&options.Log, "l", "", "Log file path")
	flag.BoolVar(&options.Dry, "dry", false, "Dry run mode")
	flag.StringVar(&options.Pattern, "pattern", "/data/appsinstalled/*.tsv.gz", "File pattern to process")
	flag.StringVar(&options.IDFA, "idfa", "127.0.0.1:33013", "IDFA memcached address")
	flag.StringVar(&options.GAID, "gaid", "127.0.0.1:33014", "GAID memcached address")
	flag.StringVar(&options.ADID, "adid", "127.0.0.1:33015", "ADID memcached address")
	flag.StringVar(&options.DVID, "dvid", "127.0.0.1:33016", "DVID memcached address")
	flag.IntVar(&options.Processes, "processes", 1, "Number of worker processes")

	flag.Parse()

	// Setup logging
	if options.Log != "" {
		logFile, err := os.OpenFile(options.Log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			log.Fatalf("Cannot open log file: %v", err)
		}
		defer logFile.Close()
		log.SetOutput(logFile)
	}

	log.SetFlags(log.LstdFlags | log.Lshortfile)

	if options.Test {
		prototest()
		return
	}

	deviceMemc := map[string]string{
		"idfa": options.IDFA,
		"gaid": options.GAID,
		"adid": options.ADID,
		"dvid": options.DVID,
	}

	log.Printf("Memc loader started with options: %+v", options)

	files, err := filepath.Glob(options.Pattern)
	if err != nil {
		log.Fatalf("Cannot glob pattern %s: %v", options.Pattern, err)
	}

	for _, file := range files {
		processFile(file, deviceMemc, options)
	}
}
