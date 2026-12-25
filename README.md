# hamqsl-cli
A command-line tool that prints current solar-terrestrial data and HF/VHF band conditions in colour.

The data comes from the [hamqsl.com XML feed](https://www.hamqsl.com/solarxml.php), provided by [N0NBH](http://www.n0nbh.com).

## Requirements

- Go 1.21 or later
- A terminal that supports ANSI colours
- Internet access

## Build and run
```sh
go build
./hamqsl-cli
```

To install the program into your Go binary directory:

```sh
go install .
```

If the program cannot reach the feed or read the response, it prints an error and exits with status 1.

## License
[Apache License 2.0](LICENSE)
