# Building Flywheel Lumen v1.3.0

Use a clean Windows x64 checkout. The application uses the Go standard library with cgo disabled. The build uses windres to compile the Windows file properties from version.rc. Neither tool is needed to run Lumen.

## Reproduce the unsigned build

Put these tools’ bin directories on PATH in the current PowerShell session.

| Tool | Archive SHA-256 |
| --- | --- |
| [Go 1.27.5 for Windows AMD64](https://dl.google.com/go/go1.27.5.windows-amd64.zip) | `d32fac0b088b92c35df5c230fd5e8a71f3b68c5196c5c53dd349cbcb989e1847` |
| [LLVM-MinGW 20261215 UCRT x86_64](https://github.com/mstorsjo/llvm-mingw/releases/download/20261215/llvm-mingw-20261215-ucrt-x86_64.zip) | `3a8a99a53ba23f48e8f9c41214e3170a97aeb1b0b7d9dd2eb4e2c514669a2797` |

From the source root, run the following commands.

```powershell
go version
Get-Command windres
.\build.ps1
Get-FileHash .\dist\Flywheel-Lumen.exe -Algorithm SHA256
```

The script checks formatting, runs vet and tests, creates version_windows_amd64.syso and builds the GUI with local paths, VCS metadata and the linker build ID omitted. The expected **unsigned** SHA-256 using these tools is `980bc2ffb72c6c27d8c3944f34f3d68c71101864988a54c4628bf33a44d13b24`. Other resource compilers may produce different bytes.

## Verify the signed download

The publisher signs the executable separately. The public build script and CI have no signing credentials. The release ZIP contains the same signed bytes as the standalone executable. Use its executable entry in SHA256SUMS.txt to verify either copy.

```powershell
Get-FileHash .\Flywheel-Lumen.exe -Algorithm SHA256
$s = Get-AuthenticodeSignature .\Flywheel-Lumen.exe
$s | Format-List Status,StatusMessage
$s.SignerCertificate | Format-List Subject,Issuer,Thumbprint
```

The Windows executable carries a **self-signed Authenticode signature** from **mvrkydev**. The certificate has no public certificate authority backing or trusted timestamp. Windows may report an untrusted root or show a security warning. Do not install the certificate as a trusted root.

Compare the SHA-256 hash of your download with `SHA256SUMS.txt` from a source you trust. The signing certificate’s SHA-256 fingerprint is `353DEEF1CB72949AD67140547FFEECDF05E0FFB63DAF9AFEF495AA5CC7D85C1D`.

The Thumbprint field shows the SHA-1 certificate identifier `26A35FEF406BF858193126D0BC00CD7112A9BA05`. The certificate fingerprint, executable hash and unsigned build hash refer to different data.

## Source layout

The root is one Go package. The effect files and engine implement rendering and packet packing. The Windows files handle HID, the dashboard, input and the tray. The lifecycle tests use fake hardware. The workflow only builds and tests.
