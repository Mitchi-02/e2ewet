# Java OpenTelemetry Energy Extension

## Overview
A Java extension for OpenTelemetry that enhances the [RETIT OpenTelemetry Java Agent Extension](https://github.com/RETIT/opentelemetry-javaagent-extension) by appending carbon emissions data to HTTP spans.

## System Requirements
- JDK 21 or later.

## Building the Extension
The build will create a shaded JAR file: `target/bl.greenit.java-otel-energy-extension.jar`
```bash
./mvnw clean package
```

## Usage

```bash
java -javaagent:opentelemetry-javaagent.jar \
    -Dotel.javaagent.extensions=bl.greenit.java-otel-energy-extension.jar \
    -Dotel.instrumentation.jdbc.experimental.capture-query-parameters=true \
    -Dotel.instrumentation.common.enduser.id.enabled=true \
    -Dotel.instrumentation.jdbc.statement-sanitizer.enabled=true \
    -Dbl.greenit.log.disk.demand=true \
    -Dbl.greenit.log.network.demand=true \
    -Dbl.greenit.emissions.cloud.provider=AWS \
    -Dbl.greenit.emissions.cloud.provider.region=eu-west-3 \
    -jar target/app.jar
```

## Configuration

### Resource Monitoring Configuration
```bash
-Dbl.greenit.log.cpu.demand=true

-Dbl.greenit.log.heap.demand=true

-Dbl.greenit.log.disk.demand=true

-Dbl.greenit.log.network.demand=true
```

### Cloud Provider Configuration

```bash
# Cloud provider (aws, azure, gcp)
-Dbl.greenit.cloud.provider=aws

# Region (for AWS provider for example)
-Dbl.greenit.cloud.provider.region=us-east-1

# Instance type
-Dbl.greenit.cloud.provider.instance.type=m5.large
```

### Additional OpenTelemetry Configuration
```bash
# Enables end-user ID extraction from requests (default: false)
-Dotel.instrumentation.common.enduser.id.enabled=true
```

```bash
# Captures SQL query parameters in spans (default: false)
-Dotel.instrumentation.jdbc.experimental.capture-query-parameters=true

# Sanitizes SQL statements by removing or masking sensitive data (default: false)
-Dotel.instrumentation.jdbc.statement-sanitizer.enabled=true
```

## Carbon Emissions Data

The extension automatically adds the following carbon emissions attributes to HTTP spans:
- `bl.greenit.emissions.cpu.power.min`: CPU power consumption at idle (watts).
- `bl.greenit.emissions.cpu.power.max`: CPU power consumption at 100% (watts).
- `bl.greenit.emissions.embodied.emissions.minute.mg`: Embodied emissions per minute (mg).
- `bl.greenit.emissions.memory.energy.gb.minute`: Memory energy consumption (kWh/GB/min).
- `bl.greenit.emissions.storage.energy.gb.minute`: Storage energy consumption (kWh/GB/min).
- `bl.greenit.emissions.network.energy.gb.minute`: Network energy consumption (kWh/GB/min).
- `bl.greenit.emissions.pue`: Power Usage Effectiveness of the datacenter.
- `bl.greenit.emissions.gef`: Grid Emissions Factor (kg CO2/kWh).