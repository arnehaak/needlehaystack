package main

import (
  "os"
  "fmt"
  "encoding/hex"
  "bytes"
)

func main() {

  // ./needlehaystack replaceonce test_in.bin B88E18BB7D10139DCC B00BBABEBEEFD00D42 test_out.bin
  // ./needlehaystack replaceall  test_in.bin B88E18BB7D10139DCC B00BBABEBEEFD00D42 test_out.bin

  if len(os.Args) != 6 {
    fmt.Printf("Unexpected number of command line parameters!\n")
    os.Exit(1)
  }

  opMode         := os.Args[1]
  fileSrc        := os.Args[2]
  needleBytesStr := os.Args[3]
  substBytesStr  := os.Args[4]
  fileDst        := os.Args[5]

  if (opMode != "replaceonce") && (opMode != "replaceall") {
    fmt.Printf("Unsupported opmode!\n")
    os.Exit(1)
  }

  needleBytes, err := hex.DecodeString(needleBytesStr)
  if err != nil {
    fmt.Printf("Failed to decode needle bytes!\n")
    os.Exit(1)
  }

  substBytes, err := hex.DecodeString(substBytesStr)
  if err != nil {
    fmt.Printf("Failed to decode subst bytes!\n")
    os.Exit(1)
  }

  if len(substBytes) != len(needleBytes) {
    fmt.Printf("Byte sequence length mismatch!\n")
    os.Exit(1)
  }

  if len(needleBytes) < 1 {
    fmt.Printf("Byte sequence is too short!\n")
    os.Exit(1)
  }

  fmt.Printf("Going to substitute %d bytes...\n", len(needleBytes))

  fileContentOrig, err := os.ReadFile(fileSrc)
  if err != nil {
    fmt.Printf("Error reading file: %s\n", err.Error())
    os.Exit(1)
  }

  if bytes.Count(fileContentOrig, needleBytes) == 0 {
    fmt.Printf("Needle not found in file!")
    os.Exit(1)
  }

  if (opMode == "replaceonce") && (bytes.Count(fileContentOrig, needleBytes) > 1) {
    fmt.Printf("Multiple needle occurences in file, even though only one is expected!")
    os.Exit(1)
  }

  fileContentModified := bytes.ReplaceAll(fileContentOrig, needleBytes, substBytes)

  err = os.WriteFile(fileDst, fileContentModified, 0755)
  if err != nil {
    fmt.Printf("Error writing file: %s\n", err.Error())
    os.Exit(1)

  }

  fmt.Printf("Finished successfully!\n")
  os.Exit(0)
}
