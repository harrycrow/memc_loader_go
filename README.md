# Memcached Loader Go

This is a Go implementation of the Python memcached loader for processing appsinstalled data files.

## Features

- **Protocol Buffer Support**: Uses protobuf for data serialization
- **Gzip File Processing**: Reads compressed TSV files
- **Concurrent Processing**: Multi-worker processing with configurable worker count
- **Memcached Integration**: Stores processed data in memcached servers
- **Error Rate Monitoring**: Tracks error rates and validates against acceptable thresholds
- **File Management**: Automatically renames processed files with dot prefix
- **Dry Run Mode**: Test mode without actually writing to memcached

## Installation

1. **Install Protocol Buffers**:
   ```bash
   brew install protobuf
   ```

2. **Install Go protobuf plugin**:
   ```bash
   go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
   ```

3. **Generate protobuf code**:
   ```bash
   export PATH=$PATH:$(go env GOPATH)/bin
   protoc --go_out=. appsinstalled.proto
   ```

4. **Build the application**:
   ```bash
   CGO_ENABLED=0 go build -o memc_loader_go main.go memcache.go
   ```

## Usage

### Basic Usage

```bash
./memc_loader_go/main [options]
```

### Options

- `-t`: Run protobuf test
- `-l <file>`: Log file path
- `--dry`: Dry run mode (don't write to memcached)
- `--pattern <pattern>`: File pattern to process (default: `/data/appsinstalled/*.tsv.gz`)
- `--idfa <addr>`: IDFA memcached address (default: `127.0.0.1:33013`)
- `--gaid <addr>`: GAID memcached address (default: `127.0.0.1:33014`)
- `--adid <addr>`: ADID memcached address (default: `127.0.0.1:33015`)
- `--dvid <addr>`: DVID memcached address (default: `127.0.0.1:33016`)
- `--processes <n>`: Number of worker processes (default: 1)

### Examples

**Run protobuf test**:
```bash
./memc_loader_go/main -t
```

**Dry run with custom pattern**:
```bash
./memc_loader_go/main --dry --pattern "./data/*.tsv.gz" --processes 4
```

**Process with custom memcached addresses**:
```bash
./memc_loader_go/main --idfa "localhost:11211" --gaid "localhost:11212" --adid "localhost:11213" --dvid "localhost:11214"
```

## Data Format

The application processes TSV files with the following format:
```
device_type    device_id    latitude    longitude    app_ids
```

Example:
```
idfa    1rfw452y52g2gq4g    55.55    42.42    1423,43,567,3,7,23
gaid    7rfw452y52g2gq4g    55.55    42.42    7423,424
```

## Architecture

### Components

1. **Protocol Buffer Handler**: Serializes/deserializes UserApps data
2. **File Processor**: Reads gzipped TSV files
3. **Worker Pool**: Concurrent processing of data lines
4. **Memcached Client**: Custom implementation for storing data
5. **Error Rate Calculator**: Monitors processing success rates

### Data Flow

1. Read gzipped TSV files matching the pattern
2. Parse each line into AppsInstalled struct
3. Serialize data using protobuf
4. Store in appropriate memcached server based on device type
5. Calculate error rates and rename processed files

### Error Handling

- **Normal Error Rate**: 1% (0.01)
- Files with no processed records are renamed with dot prefix
- High error rates (>1%) are logged as failures
- Invalid data lines are logged and skipped

## Differences from Python Version

### Improvements

1. **Custom Memcached Client**: Simple, reliable implementation
2. **Better Error Handling**: More detailed error messages
3. **Go Concurrency**: Native goroutines and channels
4. **Static Binary**: No external dependencies at runtime

### Features Maintained

- ✅ Protocol buffer serialization
- ✅ Gzip file processing
- ✅ Concurrent processing
- ✅ Error rate calculation
- ✅ File renaming
- ✅ Dry run mode
- ✅ Command line options
- ✅ Logging

## Dependencies

- `google.golang.org/protobuf`: Protocol buffer support
- `github.com/golang/protobuf`: Legacy protobuf support

## Building

```bash
# Generate protobuf code
protoc --go_out=. appsinstalled.proto

# Build binary
CGO_ENABLED=0 go build -o memc_loader_go main.go memcache.go
```

## Testing

```bash
# Run protobuf test
./memc_loader_go/main -t

# Dry run test
./memc_loader_go/main --dry --pattern "./test/*.tsv.gz"
```

## License

This implementation follows the same functionality as the original Python version. 