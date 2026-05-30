# Norynth Logistics Go SDK

```bash
go get github.com/norynth/logistics-go
```

## Usage

```go
package main

import (
    "fmt"
    "github.com/norynth/logistics-go"
)

func main() {
    client := logistics.NewClient("nk_live_xxxxxxxxxxxx")

    // Track a shipment
    shipment, err := client.Tracking.Track("fedex", "7945XXXXXX")
    if err != nil {
        panic(err)
    }

    fmt.Println(shipment.Status) // "in_transit"
}
```

## Documentation

Full API reference: https://logistics.norynth.com/docs

## License

MIT
