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
Enter multi-line encoded or decoded text (Ctrl+D <linux or macOS> - OR - Ctrl+Z Enter <Windows> to finish):
[19  ]__[9 o]__
[14  ]o[21 O]o
[10  ]o[29 O]o
[7  ]o[35 O]o
[5  ]o[39 O]o
[3  ]o[43 O]o
  o[11 O]*  *[14 O]*  *[12 O]o
 o[11 O][6  ][12 O][6  ][12 O]o
 o[12 O]o  o[14 O]o  o[13 O]o
o[49 O]o
o[4 O][5  ][31 O][5  ][4 O]o
o[6 O] [35 O] [6 O]o
 *[5 O]  [33 O]  [5 O]*
 *[6 O]  *[29 O]*  [6 O]*
  *[6 O]  *[27 O]*  [6 O]*
[5  ]*[6 O]o  *[23 O]*  o[6 O]*
[5  ]*[7 O]o  *[17 O]*  o[7 O]*
[7  ]*[8 O]o  *[11 O]*  o[8 O]*
[10  ]*[8 O]o[11  ]o[8 O]*
[14  ]*[21 O]*
[19  ]""[9 o]""
^Z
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
$ go run . --multi-line --encode
Enter multi-line encoded or decoded text (Ctrl+D <linux or macOS> - OR - Ctrl+Z Enter <Windows> to finish):
                   __ooooooooo__
              oOOOOOOOOOOOOOOOOOOOOOo
          oOOOOOOOOOOOOOOOOOOOOOOOOOOOOOo
       oOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOo
     oOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOo
   oOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOo
  oOOOOOOOOOOO*  *OOOOOOOOOOOOOO*  *OOOOOOOOOOOOo
 oOOOOOOOOOOO      OOOOOOOOOOOO      OOOOOOOOOOOOo
 oOOOOOOOOOOOOo  oOOOOOOOOOOOOOOo  oOOOOOOOOOOOOOo
oOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOo
oOOOO     OOOOOOOOOOOOOOOOOOOOOOOOOOOOOOO     OOOOo
oOOOOOO OOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOO OOOOOOo
 *OOOOO  OOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOO  OOOOO*
 *OOOOOO  *OOOOOOOOOOOOOOOOOOOOOOOOOOOOO*  OOOOOO*
  *OOOOOO  *OOOOOOOOOOOOOOOOOOOOOOOOOOO*  OOOOOO*
     *OOOOOOo  *OOOOOOOOOOOOOOOOOOOOOOO*  oOOOOOO*
     *OOOOOOOo  *OOOOOOOOOOOOOOOOO*  oOOOOOOO*
       *OOOOOOOOo  *OOOOOOOOOOO*  oOOOOOOOO*
          *OOOOOOOOo           oOOOOOOOO*
              *OOOOOOOOOOOOOOOOOOOOO*
                   ""ooooooooo""
^Z
```

To encode art in a text file:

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
