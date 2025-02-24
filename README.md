# **art-decoder** 🎨🔠

_A command-line tool for encoding and decoding art data into text-based representations._

## **📜 Overview**

`art-decoder` is a command-line tool written in **Go** that converts encoded art data into text-based art and vice versa. It provides efficient encoding and decoding mechanisms with a focus on error handling, flexibility, and usability.

## **🚀 Features**

✔️ Decode encoded text back into a readable art representation  
✔️ Encode structured art data into a compact text format  
✔️ Robust error handling for invalid inputs  
✔️ CLI-friendly with user-friendly options

## **🛠 Usage**

### **Decoding Art**

To decode an encoded string:

```sh
$ go run . "ABC[10 D]EFG"
```

To decode an encoded multi line string:

```sh
$ go run . "ABC[10 D]\nEFG"
```

To decode an encoded multi line art:

```sh
$ go run . --multi-line
```

To decode an encoded text file:

```sh
$ go run . "inputs/lions.encoded.txt"
```

### **Encoding Art**

To encode string of characters:

```sh
$ go run . "#####-_-_-_-_-_-#####" --encode
```

To encode multi line string:

```sh
$ go run . "#####-_-_-\n_-_-_-#####" --encode
```

To encode multi line art:

```sh
$ go run . --encode --multi-line
```

To encode art in a text file:

```sh
$ go run . "inputs/cats.art.txt" --encode
```

### **Help**

```sh
go run . -h
```

## **📂 Project Structure**

```
art-decoder/
│── cmd/               # Core logic (encoding, decoding)
│── inputs/            # Input data to be encoded or decoded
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

## **👥 Contributors**

👤 **Your Name** – [GitHub Profile](https://github.com/your-username)

## **📜 License**

This project is licensed under the **MIT License** – see the [LICENSE](LICENSE) file for details.

## **💬 Feedback & Contributions**

Have a feature request or found a bug? Open an issue [here](https://github.com/your-username/art-decoder/issues).

Pull requests are welcome! Please check the [CONTRIBUTING.md](CONTRIBUTING.md) before submitting changes.
