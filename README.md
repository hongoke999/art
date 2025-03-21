# **art-interface** 🎨🖥️

_A web interface for the shapes-decoder project, allowing artists to easily decode encoded text-based art._

## **📜 Overview**

`art-interface` is a web-based application written in **Go**, designed to provide an intuitive and user-friendly interface for artists to decode encoded text-based art. It extends the functionality of the `shapes-decoder` project by offering a visually appealing frontend, eliminating the need for command-line interactions.

## **🚀 Features**

- **Web-Based Interface:** Easily input encoded text and view decoded artwork in a browser.
- **Go-Powered Backend:** Handles decoding requests efficiently.
- **User-Friendly Design:** Minimalist and artistic UI for a seamless experience.
- **HTTP Endpoints:** Supports GET and POST requests for interaction.
- **Error Handling:** Provides feedback on malformed inputs.
- **Expandable Functionality:** Optionally includes an encoder for text-based art.

## **🛠 Installation & Setup**

### **Prerequisites**

- Go (latest version recommended)
- A web browser (Chrome, Firefox, Edge, etc.)

### **Cloning the Repository**

```sh
$ git clone https://gitea.koodsisu.fi/chakahongoke/art.git
$ cd art-interface
```

### **Running the Server**

```sh
$ go run server/main.go
```

The server will start, and you can access the interface in your browser at:

```
Server running at http://localhost:8080
```

## **📂 Project Structure**

```
art-decoder/
│── cmd/               # Core logic (encoding, decoding).
│── console            # Includes main.go, the CLI entry point, and its README file.
│── inputs/            # Contains data to be encoded or decoded.
    │── decoded/       # Files to be decoded.
    │── encoded/       # Files to be encoded.
│── ioutils/           # Helper functions.
│── server/            # Includes main.go, the web interface entry point.
│── tests/             # Unit tests.
│── README.md          # Project documentation.
```

## **🔗 HTTP Endpoints**

### **GET /**

- Returns the main page of the web interface.
- Response: **200 OK**

### **POST /decoder**

- Accepts encoded text and returns the decoded artwork.
- Response: **202 Accepted** if successful.
- Response: **400 Bad Request** if input is malformed.

### **POST /encoder**

- Accepts decoded artwork and returns the encoded text.
- Response: **202 Accepted** if successful.
- Response: **400 Bad Request** if input is malformed.

## **🎨 User Interface**

- **Text Input:** Artists can enter encoded text for decoding or decoded artwork for encoding.
- **"Generate" Button:** Sends the input to the server for processing (decoding or encoding).
- **Result Display:** Shows the decoded artwork or encoded text based on the operation.
- **Response Status Display:** Indicates success or error messages.

## **🎨 UI & Styling**

- Styled with **CSS** to enhance the user experience.
- Uses a visually appealing font and color scheme for artists.

## **🔧 Optional Features**

- **Encoder Support:** Added encoding functionality powered by the server.

## **📌 Roadmap**

- [ ] Improve UI/UX with more customization options.
- [ ] Implement an optional encoder feature.
- [ ] Add support for file-based decoding.

Enjoy creating text-based art with `art-interface`! 🎨✨
