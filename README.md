# EESLISM Go

This program is a port of "EESLISM", a general-purpose simulation program for building thermal-environmental 
control systems consisting of both buildings and facilities, to the Go language.

The original EESLISM is written in C and is available at https://github.com/satoh-er/open_eeslism.
The Go version is checked against the C version on about 150 comparison cases (`tests/comparison/testdata/`): the `.es` output files are compared byte by byte (see "Accuracy of porting" below). It is not inferior to the C language version in terms of execution speed.

## Why porting to Go ?

The original EESLISM is littered with improper string memory handling. It was considered difficult to fix these completely. It seemed appropriate to port it to a C-compatible language with garbage collection, so we considered Carbon, Zig, and Go, and based on the popularity of the languages, we decided to try porting it to Go.

## Quick Start

For Ubuntu/Debian user
```
sudo apt install golang # if you didnot install golang
git clone https://github.com/archlabjp/eeslism-go
cd eeslism-go
go build
./eeslism-go samples/standard-plan-no-hcap-PCM-CM-fsolm.txt
```

`go build` creates the executable `eeslism-go`. Give it the input file. The weather data and catalog files are read from the `Base` directory under the current directory; use `--efl <dir>` to read them from another directory (for example `./eeslism-go doc/samples/simple_room.txt --efl Base`). Output files (`*.es`) are written next to the input file.

## How to build

We assume that the Go compiler is available.If not available, please refer to https://go.dev/doc/install to install Go.

Run next command.
```
go build
```

If you build as Windows Executable (64bit), run next command. You will get `eeslism.exe`.
```
GOOS=windows GOARCH=amd64 go build -o eeslism.exe
```

If you build as WebAssembly, run next command. You will get `eeslism.wasm`.
```
GOOS=js GOARCH=wasm go build -o eeslism.wasm
```

For other compilation targets, please refer to [here](https://go.dev/doc/install/source#environment
).

## Run samples

```
go run main.go samples/standard-plan-no-hcap-PCM-CM-fsolm.txt
```

## Creating your configuration file

See [this document](format/README.md)

## Running Speed Performance

The execution speed of the Go version is approximately 14 seconds for the standard model (a 19-room detached dwelling with a 1-month aid run and a 12-month main calculation at 30-minute intervals).
It is almost as fast as the optimized build of open_eeslism.

```
$ time ./eeslism-go samples/standard-plan-no-hcap-PCM-CM-fsolm.txt
real    0m13.970s
user    0m13.328s
sys     0m1.014s
```

Under the same conditions, open_eeslism (Release build + O3 optimized) yields the following results
```
real    0m13.933s
user    0m12.433s
sys     0m1.442s
```


## Porting Policy

In porting from C to Go language, we keep the changes to a minimum. We also try to keep the source code names as one-to-one as possible. For example, if the original source code name is name.c, the ported source code name is name.go. This is to facilitate verification in case of mistakes by maintaining the correspondence.

All simulation code is stored in a single package, `eeslism` (`eeslism/` directory). In Go, a function whose name starts with a lowercase letter is private to its package. In order to keep the original C function names, all code is kept in this one package.

### Accuracy of porting

`TestComparisonBytes` (`eeslism/comparison_bytes_test.go`) runs the current Go version on every comparison case and compares each `.es` file with the C version's output byte by byte. In a normal build, the only differences are those registered in an allow list with a reason (e.g. the sign of `-0`, a 1 in the last digit caused by the math library); built with `-tags cmath`, which uses the same math library as C, all files are byte-identical (except one C baseline that is 0 bytes). See the "Testing Strategy" section of [CLAUDE.md](CLAUDE.md). EESLISM is a very versatile program with a long history, and features not covered by the comparison cases still need validation.

## Internal Structure

Please refer to [this picture](eeslism_data_structure.png) for data structure.

## Author

Wataru Uda

## License

Distributed under the GPL-2.0 License. See [LICENSE](LICENSE) for more information.
