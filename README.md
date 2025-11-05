# The “UNSIGNED CERTIFICATE” PEM File

A somewhat-niche problem that comes up at Certificate Authorities is the need to handle the contents of a certificate
before signing it. Two typical examples might be for pre-issuance linting, or storing in an audit log prior to signing.
The format of X509 leads itself to a natural way to do this, which this document outlines in hopes of greater
interoperability.

A full certificate is defined by the following ASN.1, encoded in DER:

```
Certificate  ::=  SEQUENCE  {
tbsCertificate       TBSCertificate,
signatureAlgorithm   AlgorithmIdentifier,
signatureValue       BIT STRING
}
```

The first field in a Certificate is the TBSCertificate, which has all of the ‘usual’ parts you know and love from X509.
TBS stands for “To Be Signed”, and is what the signature is computed over.

If we want to distribute certificates before they’re signed, then the obvious thing to do is to store the
TBSCertificate, either directly as DER bytes, or encoded into a PEM file.

Unfortunately, many tools don’t support this today. At a minimum, it would be very helpful for certificate linting tools
to take a TBSCertificate, and debugging tools to print human-readable representations of a TBSCertificate.

Because PEM is a useful way to ascii-ify a DER encoded certificate and store some context on what the heck it is, I
propose using the common PEM type “UNSIGNED CERTIFICATE” for storing a TBSCertificate in PEM.

For DER, I suggest using the .tbs file extension.

This repository contains a tool, `unsign`, which converts a regular certificate PEM file into an UNSIGNED CERTIFICATE.

# Usage

The tool takes positional arguments as input files:

Usage:
```
unsign [--format=pem|der] [--output=pem|der] <certificate-file> [certificate-file ...]
```

Flags:
```
   --format=[der|pem]  Input format to read. Defaults to PEM if not specified
   --output=[der|pem]  Output format to write. Defaults to PEM if not specified
```

