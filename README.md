

Build the docker image
```
 docker build -t my-custom-collector . 
```

Docker command to run once built
```
docker run --rm -it \
  -p 4318:4318 \
  -v "$(pwd)/example/config.yaml":/etc/otelcol/config.yaml \
  -v "$(pwd)/example/sourcetypes.yaml":/etc/otelcol/sourcetypes.yaml \
  my-custom-collector \
  --config=/etc/otelcol/config.yaml
```


CURL Command to test

```
curl -X POST -H "Content-Type: application/json" -d '{
  "resourceLogs": [
    {
      "scopeLogs": [
        {
          "scope": {},
          "logRecords": [
            {
              "timeUnixNano": "1672531200000000000",
              "body": { "stringValue": "2025-08-05T10:30:00.123Z - User logged in successfully." },
              "attributes": [
                { "key": "sourcetype", "value": { "stringValue": "app.log" } }
              ]
            }
          ]
        }
      ]
    }
  ]
}' http://localhost:4318/v1/logs
```