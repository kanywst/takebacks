package main

import "os"

func init() { _ = os.Remove("a") }
