# statistics-service-sdk-go

Go client SDK for the
[statistics-service](https://github.com/kerimovok/statistics-service) API
(events aggregation and filtering).

## Installation

```bash
go get github.com/kerimovok/statistics-service-sdk-go
```

## Usage

```go
import statisticssdk "github.com/kerimovok/statistics-service-sdk-go"

client, err := statisticssdk.NewClient(statisticssdk.Config{
    BaseURL: "http://localhost:3006",
    Timeout: 30 * time.Second,
})
if err != nil {
    log.Fatal(err)
}

// Single aggregate endpoint (format=chart|list|counts)
resp, err := client.EventsAggregate(ctx, "format=chart&interval=day&series_by=service")
if err != nil {
    if apiErr, ok := statisticssdk.IsAPIError(err); ok {
        // handle API error (apiErr.StatusCode, apiErr.Message)
    }
    log.Fatal(err)
}
// resp.Data, resp.Meta

// Dedicated endpoints
chartResp, _ := client.EventsChart(ctx, "interval=day&series_by=service")
countsResp, _ := client.EventsCounts(ctx, "group_by=service")
listResp, _ := client.EventsList(ctx, "page=1&per_page=20")
```

## Endpoints

- `EventsAggregate(ctx, queryString)` — GET /api/v1/events/aggregate
- `EventsChart(ctx, queryString)` — GET /api/v1/events/chart
- `EventsCounts(ctx, queryString)` — GET /api/v1/events/counts
- `EventsList(ctx, queryString)` — GET /api/v1/events/list
