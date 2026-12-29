# Awesome Ascii

Awesome Ascii is a command-line interface (CLI) tool designed to transform images into ASCII text art.
It processes an input image by scaling, converting it to grayscale, and then mapping the pixel values to ASCII characters.
The resulting ASCII art can be output directly to the terminal or saved to a file.
The command also allows for adjusting the concurrency level to optimize performance.

# Install

| Platform | Command |
| --- | --- |
| macOS, Linux (Homebrew) | `brew tap somebodyawesome-dev/awesome-ascii https://github.com/somebodyawesome-dev/awesome-ascii`<br>`brew install --cask somebodyawesome-dev/awesome-ascii/awesome-ascii` |
| Windows (Scoop) | `scoop bucket add awesome-ascii https://github.com/somebodyawesome-dev/awesome-ascii`<br>`scoop install awesome-ascii/awesome-ascii` |
| Docker | `docker run --rm -it -v "${PWD}:/work" ghcr.io/somebodyawesome-dev/awesome-ascii -i photo.jpg` |
| Go | `go install github.com/somebodyawesome-dev/awesome-ascii@latest` |

The [releases page](https://github.com/somebodyawesome-dev/awesome-ascii/releases/latest) has `.deb`, `.rpm`, `.apk` and Arch Linux packages,
and archives for Linux, macOS, Windows, FreeBSD, OpenBSD, NetBSD and DragonFly BSD.
The packages are not signed, so install them with `apt install ./<file>.deb`, `dnf install ./<file>.rpm`, `apk add --allow-untrusted <file>.apk` or `pacman -U <file>.pkg.tar.zst`.

With Docker on Linux, add `--user "$(id -u):$(id -g)"` when you use `-o`, so that you own the output file.

To check that a download was built by this repository, run `gh attestation verify <file> --repo somebodyawesome-dev/awesome-ascii`.

# Example

This is a basic example on how to convert an image to Ascii

```
awesome-ascii -i images/darkness.png -a extended -w 150
```

---

- ### Before

![The original image](images/darkness.png)

- ### After

![The image drawn with ASCII characters](images/darkness-ascii.png)

- ### After, in color (add `-C`)

![The image drawn with colored ASCII characters](images/darkness-color.png)

This is a list of Flags you can use to manipulate the output:

```
Flags:
  -a, --ascii-type AsciiCharType   Determine which set of ascii characters will be used (default basic)
  -C, --color                      Select if the image should be colored or not
  -c, --concurrency int            Set GOMAXPROCS (default 16)
  -h, --help                       help for awesome-ascii
  -i, --input string               An image path which will be converted to ASCII
  -o, --output string              An output path for the converted image
  -v, --version                    version for awesome-ascii
  -w, --width uint16               An image path which will be converted to ASCII (default 154)
```

You can also choose which characters pool to use for conversion, this is the list of Ascii characters supported

- basic (@%#\*+=-:. )
- binary (01)
- contrast (@#S%?\*+;:,. )
- extended (@W#98B0%Zq6x2t!i\*|~-:. )
- high_detail (@$B%8&WM#\*oahkbdpqwmZO0QLCJUYXzcvunxrjft/|()1{}[]?-\*+~<>i!lI;:,\"^`'. )

---

You can achieve the same output in an interactive way, you just need to type the command below to open interactive CLI

```
awesome-ascii interactive
```

Running the following command will open the CLI in interactive mode

![interactive CLI](https://utfs.io/f/2af7e08f-4d8f-43bf-9ddc-89812a6c71d3-sy3kwy.png)

# Sobel

a command-line interface (CLI) command to process images using the Sobel edge detection algorithm.

This command reads an input image, scales it to the desired width, converts it to grayscale, and then applies the Sobel algorithm to highlight the edges.

The resulting edge-detected image is then transformed into ASCII art.
Users can choose to display the ASCII art directly in the terminal or save it to a file.

# Example

This is a basic example on how to convert a image to Ascii art using sobel

```
awesome-ascii sobel -i images/dizzy.png -w 160 -t 200
```

---

- ### Before

![The original image](images/dizzy.png)

- ### After

![The edges of the image drawn with ASCII characters](images/dizzy-sobel.png)

You can find here the list of flags to manipulate the output of a Sobel image

```
Flags:
  -C, --color                      Select if the image should be colored or not
  -h, --help                       help for sobel
  -i, --input string               An image path which will be converted to ASCII
  -o, --output string              An output path for the converted image
  -t, --threshold uint8            Threshold between 0..255 to control intensity of assci in the edges of the image (default 130)
  -w, --width uint16               An image path which will be converted to ASCII (default 314)
```

# Releasing

Versions follow [Semantic Versioning](https://semver.org) and come from the git tag. To release, tag a commit on `main`:

```
git tag v0.1.0
git push origin v0.1.0
```

The release workflow runs the tests, then publishes the binaries, packages, Docker image, Homebrew cask and Scoop manifest.
Release notes list the `feat`, `fix`, `perf` and breaking (`!`) commits since the previous tag.
A tag such as `v1.0.0-rc.1` becomes a pre-release and leaves Homebrew, Scoop and the Docker `latest` tag unchanged.
