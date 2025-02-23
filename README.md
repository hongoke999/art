# art-decoder

`art-decoder` is a command-line tool designed to convert encoded art data into text-based art. It provides an efficient way to generate large text-based images while minimizing manual repetition. The tool supports both decoding and encoding functionalities, allowing users to expand shorthand descriptions into full text-based images and compress existing text art into a compact format.

## 📌 Features

- **Decoder**: Expands shorthand character sequences into full text-based representations.
- **Encoder**: Converts text-based images into a compressed format for easy reuse.
- **Multi-line Support**: Allows encoding and decoding of multi-line ASCII art.
- **Error Handling**: Detects and reports malformed input structures.
- **CLI-Friendly**: Works seamlessly as a command-line utility with simple arguments.

## 🎨 Use Case

Chris, a local artist, frequently creates text-based images. However, manually repeating patterns is time-consuming. `art-decoder` simplifies this process by providing an intuitive shorthand format to define repeated characters.

For example, this encoded input:

```
[5 #][5 -_]-[5 #]

```

Expands to:

```

#####-----_-#####

```

## 🔧 Installation

Ensure you have Go installed. Then, clone the repository and build the tool:

```sh
git clone https://github.com/your-repo/art-decoder.git
cd art-decoder
go build -o art-decoder

Alternatively, you can run it directly:

go run .


🚀 Usage
Decoding Mode

To decode an encoded text pattern:

art-decoder --decode "[5 #][5 -_]-[5 #]"

Output:

#####-_-_-_-_-_-#####

Encoding Mode

To encode an existing text-based image:

art-decoder --encode "#####-_-_-_-_-_-#####"

Output:

```

[5 #][5 -_]-[5 #]

```

Multi-line Mode

Enable multi-line decoding/encoding with an optional flag:

art-decoder --decode-multi "file.txt"
art-decoder --encode-multi "ascii-art.txt"

⚠️ Error Handling

The tool ensures valid input formatting. It will display Error and exit if:

    The first argument inside brackets is not a number.
    Arguments are not separated by a space.
    The second argument (string to repeat) is missing.
    Square brackets are unbalanced.

Example of an invalid input:

art-decoder --decode "[abc ##]"

Output:

Error

🎯 Future Enhancements

    Customizable delimiters for encoding/decoding.
    Support for different text alignment options.
    Additional ASCII art formatting features.

📄 License

This project is open-source and available under the MIT License.


This `README.md` provides a clear introduction, installation steps, usage instructions, error handling details, and future enhancement possibilities. Let me know if you'd like to tweak anything further! 🚀

```

decode:
go run . "[5 #]$$[6 *#]"

decode multi-line:
go run . --multi-line

decode mulit-line inline:
go run . "[5 #]RR\nT[6 *#]"

encode:
go run . "&_#_#_#_#_#_#" --encode

encode multi-line:
go run . --encode --multi-line

encode multi-line inline:
go run . "&_#_#_#\n_#_#_#" --encode
