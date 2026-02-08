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

// Single aggregate endpoint (format=time-series|list|grouped-counts)
resp, err := client.EventsAggregate(ctx, "format=time-series&interval=day&series_by=service")
if err != nil {
    if apiErr, ok := statisticssdk.IsAPIError(err); ok {
        // handle API error (apiErr.StatusCode, apiErr.Message)
    }
    log.Fatal(err)
}
// resp.Data, resp.Meta

// Dedicated endpoints
timeSeriesResp, _ := client.EventsTimeSeries(ctx, "interval=day&series_by=service")
groupedCountsResp, _ := client.EventsGroupedCounts(ctx, "group_by=service")
listResp, _ := client.EventsList(ctx, "page=1&per_page=20")
```

## Endpoints

- `EventsAggregate(ctx, queryString)` — GET /api/v1/events/aggregate
- `EventsTimeSeries(ctx, queryString)` — GET /api/v1/events/time-series
- `EventsGroupedCounts(ctx, queryString)` — GET /api/v1/events/grouped-counts
- `EventsList(ctx, queryString)` — GET /api/v1/events/list
