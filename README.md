# **art-decoder** 🎨🔠

_A command-line tool for encoding and decoding art data into text-based representations._

## **📜 Overview**

`art-decoder` is a command-line tool designed in **Go** to convert encoded art data into text-based art. It provides an efficient way to generate large text-based images while minimizing manual repetition. The tool supports both decoding and encoding functionalities, allowing users to expand shorthand descriptions into full text-based images and compress existing text art into a compact format.

## **🚀 Features**

✔️ **Decoder:** Expands shorthand character sequences into full text-based representations.
✔️ **Encoder:** Converts text-based images into a compressed format for easy reuse.
✔️ **Multi-line Support:** Allows encoding and decoding of multi-line ASCII art.
✔️ **Error Handling:** Detects and reports malformed input structures.
✔️ **CLI-Friendly:** Works seamlessly as a command-line utility with simple arguments.

## **🛠 Usage**

### **Decoding Art**

To decode a single line encoded text:

```sh
$ go run . "ABC[10 D]EFG"
```

To decode a single line encoded text to multi line output:

```sh
$ go run . "ABC[10 D]\nEFG"
```

To decode a multi line encoded text to text-based art:

```sh
$ go run . --multi-line

Ctrl+D <linux or macOS> - OR - Ctrl+Z Enter <Windows> to finish:

Enter encoded text to be converted to text art.

[8  ]@|\[2 @]
[7  ]-[2  ][4 @]
[6  ]/7[3  ][4 @]
[5  ]/[4  ][6 @]
[5  ]\-' [8 @]`-[15 _]
[6  ]-[9 @][13  ]/[4  ]\
 [7 _]/[4  ]/_[7  ][6 _]/[6  ]|[10 _]-
/,[10 _]/[2  ]`-.[3 _]/,[13 _][10 -]_)
^Z
```

To decode encoded data from a text file to text-based art:

```sh
$ go run . "inputs/lions.encoded.txt"
```

### **Encoding Art**

To encode a single line text to a compressed format:

```sh
$ go run . "#####-_-_-_-_-_-#####" --encode
```

To encode a single line text to a multi line compressed format:

```sh
$ go run . "#####-_-_-\n_-_-_-#####" --encode
```

To encode multi line art to a compressed format:

```sh
$ go run . --multi-line --encode

Ctrl+D <linux or macOS> - OR - Ctrl+Z Enter <Windows> to finish:

Enter text art to be encoded.

        @|\@@
       -  @@@@
      /7   @@@@
     /    @@@@@@
     \-' @@@@@@@@`-_______________
      -@@@@@@@@@             /    \
 _______/    /_       ______/      |__________-
/,__________/  `-.___/,_____________----------_)
^Z
```

To encode art from a text file to a compressed format:

```sh
$ go run . "inputs/cats.art.txt" --encode
```

### **Help**

```sh
go run .
```

or

```sh
go run . -h
```

## **📂 Project Structure**

```
art-decoder/
│── cmd/               # Core logic (encoding, decoding)
│── inputs/            # Contains data to be encoded or decoded
    │── decoded/       # Files to be decoded
    │── encoded/       # Files to be encoded
│── ioutils/           # Helper functions
│── tests/             # Unit tests
│── main.go            # Entry point
│── README.md          # Project documentation
```

## **🧪 Testing**

Run unit tests using:

```sh
go test art-decoder/tests
```

## **📌 Roadmap**

- [ ] Improve support for complex art encoding
- [ ] Implement additional encoding formats
- [ ] Add color and metadata support
