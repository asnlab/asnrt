# asnrt v2 — the Go runtime library of asndt

`github.com/asnlab/asnrt/v2` is the public part of the Go runtime library of [asndt](https://asnlab.org), the ASN.1 toolchain: what the Go code its code generator asngc writes imports, and what programs use to encode, decode and validate ASN.1 values with that code. It has no dependencies outside Go's standard library.

```sh
go get github.com/asnlab/asnrt/v2
```

```go
req := &myhttp.GetRequest{Header_only: true, Url: "www.asnlab.org"}
buf := asnrt.Allocate(64, asnrt.PER_UNALIGNED)
if err := myhttp.GetRequest_TYPE.Encode(req, buf, myhttp.GetRequest_CONV); err != nil {
	return err
}
v, err := myhttp.GetRequest_TYPE.Decode(asnrt.Wrap(buf.Bytes(), asnrt.PER_UNALIGNED), myhttp.GetRequest_CONV)
```

The codecs themselves are the library's implementation, which comes from ASN Lab: the plugin `asnrt.so`, a free download for Linux and macOS, loaded at run time; or its source, built into the program. The plugin loads into a program built by the Go release it names, with `GOFLAGS=-trimpath` and cgo.

Version 1 (`github.com/asnlab/asnrt`) is the runtime of the earlier asndt SDK; its code does not run on v2.
