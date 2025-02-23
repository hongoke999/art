Here’s a well-structured **`README.md`** template for your **`art-decoder`** project on GitHub. It follows best practices to make your project easily understandable and accessible for contributors and users.

---

# **art-decoder** 🎨🔠

_A command-line tool for encoding and decoding art data into text-based representations._

![GitHub repo size](https://img.shields.io/github/repo-size/your-username/art-decoder)  
![GitHub contributors](https://img.shields.io/github/contributors/your-username/art-decoder)  
![GitHub license](https://img.shields.io/github/license/your-username/art-decoder)

## **📜 Overview**

`art-decoder` is a command-line tool written in **Go** that converts encoded art data into text-based art and vice versa. It provides efficient encoding and decoding mechanisms with a focus on error handling, flexibility, and usability.

## **🚀 Features**

✔️ Encode structured art data into a compact text format  
✔️ Decode encoded text back into a readable art representation  
✔️ Supports custom encoding formats  
✔️ Robust error handling for invalid inputs  
✔️ CLI-friendly with user-friendly options

## **📦 Installation**

### **Using Go (Recommended)**

Ensure you have Go installed, then run:

```sh
go install github.com/your-username/art-decoder@latest
```

### **Manual Installation**

Clone the repository and build the binary:

```sh
git clone https://github.com/your-username/art-decoder.git
cd art-decoder
go build -o art-decoder
```

## **🛠 Usage**

### **Encoding Art**

To encode an art file:

```sh
art-decoder --encode input.txt --output encoded.txt
```

### **Decoding Art**

To decode an encoded file:

```sh
art-decoder --decode encoded.txt --output decoded.txt
```

### **Help**

```sh
art-decoder --help
```

## **📂 Project Structure**

```
art-decoder/
│── cmd/               # CLI command handling
│── internal/          # Core logic (encoding, decoding)
│── tests/             # Unit tests
│── main.go            # Entry point
│── README.md          # Project documentation
│── LICENSE            # License file
```

## **🧪 Testing**

Run unit tests using:

```sh
go test ./...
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
