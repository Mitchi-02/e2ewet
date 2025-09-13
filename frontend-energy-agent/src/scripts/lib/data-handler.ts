import { OtelConfig } from "./traceability-config";
import { ENERGY_UNIT } from "./constant";
import {
    Counter,
    RawProfilerData,
    TraceabilityResponse,
    UserId,
} from "./types";
import { awaitTimeout } from "./helpers";

export const handleProfilerData = async (
    rawData: RawProfilerData,
    userEvents: string[],
    userId: UserId | null
) => {
    console.log("Processing profiler data");

    const traceData = createOtelTraceData(rawData);
    console.log("Sending trace", traceData);
    const res1 = await fetch(OtelConfig.collectorEndPoint, {
        method: "POST",
        headers: {
            "Content-Type": "application/json",
        },
        body: JSON.stringify(traceData.trace),
    });
    if (!res1.ok) {
        throw new Error(`Failed to send trace data to OTEL collector`);
    }
    console.log("Trace data sent to OTEL collector successfully");

    await awaitTimeout(OtelConfig.timeout * 1000);

    const res = await triggerTraceability(
        traceData.traceId,
        userEvents,
        userId
    );
    return res;
};

async function triggerTraceability(
    traceId: string,
    userEvents: string[],
    userId: UserId | null
): Promise<TraceabilityResponse | null> {
    if (!userId) {
        return null;
    }
    const res = await fetch(
        `${OtelConfig.traceabilityBaseUrl}/${
            userEvents.length === 0 ? "coarse-grained" : "fine-grained"
        }/${traceId}`,
        {
            method: "POST",
            headers: {
                "Content-Type": "application/json",
            },
            body: JSON.stringify(
                userEvents.length === 0
                    ? {
                          userId,
                      }
                    : {
                          userId,
                          userEvents,
                      }
            ),
        }
    );
    if (!res.ok) {
        throw new Error(
            `Failed to trigger traceability for traceId ${traceId}: ${res.statusText}`
        );
    }
    const data: TraceabilityResponse = await res.json();
    console.log("Traceability response:", data);
    return data;
}

function createOtelTraceData(rawData: RawProfilerData) {
    const traceId = generateTraceId();

    const spans: any[] = [];

    let process = rawData.processes?.find((process) =>
        process.pages?.some(
            (page) => page.url && page.url.includes(OtelConfig.targetUrl)
        )
    );
    let energyCounter: Counter | undefined;
    let baseStartTime: number | undefined;

    if (process) {
        baseStartTime = process.meta.startTime;
        energyCounter = process.counters?.find(
            (counter) =>
                counter?.category === "power" &&
                counter?.name === "Process Power"
        );
    } else {
        console.log(
            "Process with target url not found. Defaulting to parent process"
        );
        baseStartTime = rawData.meta.startTime;
        energyCounter = rawData.counters?.find(
            (counter) =>
                counter?.category === "power" &&
                counter?.name === "Process Power"
        );
        if (!energyCounter) {
            console.log("Not MacOS. Defaulting to Windows RAPL");
            energyCounter = buildAggregatedWindowsCounter(rawData.counters);
        }
    }

    if (!energyCounter || !baseStartTime) {
        throw new Error("Energy counter not found");
    }

    const timeIndex = energyCounter.samples.schema.time;
    const countIndex = energyCounter.samples.schema.count;

    //remove first value because it is not reliable
    energyCounter.samples.data.slice(1).forEach((sample) => {
        const relativeTimestamp = sample[timeIndex] ?? 0;
        const metric = sample[countIndex] ?? 1;

        const timestampNano = safeTimestampToNano(
            baseStartTime + relativeTimestamp
        );

        const endTime = safeTimestampToNano(
            baseStartTime + relativeTimestamp + 1
        );

        spans.push({
            traceId: traceId,
            spanId: generateSpanId(),
            name: "energy",
            kind: 1,
            startTimeUnixNano: timestampNano,
            endTimeUnixNano: endTime,
            attributes: [
                {
                    key: "operation",
                    value: { stringValue: "energy" },
                },
                {
                    key: "value",
                    value: { doubleValue: metric },
                },
                {
                    key: "unit",
                    value: { stringValue: ENERGY_UNIT },
                },
            ],
            droppedAttributesCount: 0,
            events: [],
            droppedEventsCount: 0,
            status: { code: 0 },
            links: [],
            droppedLinksCount: 0,
        });
    });

    return {
        trace: {
            resourceSpans: [
                {
                    resource: {
                        attributes: [
                            {
                                key: "service.name",
                                value: {
                                    stringValue: OtelConfig.frontendService,
                                },
                            },
                            {
                                key: "service.version",
                                value: {
                                    stringValue: OtelConfig.serviceVersion,
                                },
                            },
                            {
                                key: "telemetry.sdk.language",
                                value: {
                                    stringValue:
                                        OtelConfig.telemetrySdkLanguage,
                                },
                            },
                            {
                                key: "telemetry.sdk.name",
                                value: {
                                    stringValue: OtelConfig.telemetrySdkName,
                                },
                            },
                            {
                                key: "telemetry.sdk.version",
                                value: {
                                    stringValue: OtelConfig.telemetrySdkVersion,
                                },
                            },
                        ],
                        droppedAttributesCount: 0,
                    },
                    scopeSpans: [
                        {
                            scope: {
                                name: OtelConfig.scopeName,
                                version: OtelConfig.scopeVersion,
                            },
                            spans: spans,
                        },
                    ],
                },
            ],
        },
        traceId,
    };
}

const buildAggregatedWindowsCounter = (counters: Counter[]): Counter => {
    const byName = new Map<string, Counter>();
    for (const c of counters) {
        if (c?.category === "power" && c?.name) {
            byName.set(c.name, c);
        }
    }

    const base = byName.get("Power: CPU cores");

    if (!base) throw new Error("Energy counter not found");

    const pkg = byName.get("Power: CPU package");
    const dram = byName.get("Power: DRAM");
    const igpu = byName.get("Power: iGPU");

    const baseTimeIdx = base.samples.schema.time;
    const baseCountIdx = base.samples.schema.count;

    // Build quick lookup (timestamp -> value) for DRAM/iGPU using exact timestamps
    const dramByTs = toMap(dram);
    const igpuByTs = toMap(igpu);

    const aggregatedData: number[][] = base.samples.data.map((row, index) => {
        const t = row[baseTimeIdx] ?? 0;
        const baseVal = row[baseCountIdx] ?? 0;
        const pkgVal = pkg?.samples.data[index]?.[baseCountIdx] ?? 0;
        const dramVal = dramByTs.get(t) ?? 0;
        const igpuVal = igpuByTs.get(t) ?? 0;
        const sum = baseVal + pkgVal + dramVal + igpuVal;

        const newRow = [...row];
        newRow[baseCountIdx] = sum;
        return newRow;
    });

    const aggregated: Counter = {
        name: "Power: CPU + DRAM + iGPU",
        category: "power",
        description: "Power: CPU + DRAM + iGPU",
        mainThreadIndex: base.mainThreadIndex,
        samples: {
            schema: { ...base.samples.schema },
            data: aggregatedData,
        },
    };

    return aggregated;
};

const toMap = (ctr?: Counter) => {
    if (!ctr) return new Map<number, number>();
    const tIdx = ctr.samples.schema.time;
    const vIdx = ctr.samples.schema.count;
    const m = new Map<number, number>();
    for (const row of ctr.samples.data) {
        const t = row[tIdx] ?? 0;
        const v = row[vIdx] ?? 0;
        m.set(t, v);
    }
    return m;
};

function generateTraceId(): string {
    return Array.from({ length: 32 }, () =>
        Math.floor(Math.random() * 16).toString(16)
    ).join("");
}

function generateSpanId(): string {
    return Array.from({ length: 16 }, () =>
        Math.floor(Math.random() * 16).toString(16)
    ).join("");
}

function safeTimestampToNano(timestamp: number): string {
    try {
        const timestampBigInt = BigInt(Math.floor(timestamp * 1000000));
        return timestampBigInt.toString();
    } catch (error) {
        console.warn(
            "Timestamp overflow detected, using fallback value",
            timestamp
        );
        return (Date.now() * 1000000).toString();
    }
}
