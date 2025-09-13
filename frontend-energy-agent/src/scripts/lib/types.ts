export interface Counter {
    name: string;
    category: string;
    description: string;
    mainThreadIndex: number;
    samples: {
        schema: Record<string, number>;
        data: any[][];
    };
}

export interface ProcessedCounter {
    name: string;
    category: string;
    description: string;
    pid: string | null;
    url: string | null;
    mainThreadIndex: number;
    samples: {
        length: number;
        [key: string]: any;
    };
}

export interface RawProcess {
    meta: Record<string, any>;
    profilingLog: Record<string, any>;
    counters: Counter[];
    threads: Array<{
        [key: string]: any;
        "eTLD+1"?: string;
    }>;
    pages: Array<{
        url?: string;
        [key: string]: any;
    }>;
}

export interface RawProfilerData {
    meta: Record<string, any>;
    profilingLog: Record<string, any>;
    counters: Counter[];
    processes?: RawProcess[];
}

export interface TransformedProfilerData {
    meta: Record<string, any>;
    counters: ProcessedCounter[];
    processes?: RawProcess[];
}

export type UserId = string;

export interface ProfilerMessage {
    action: string;
    userId?: UserId;
}

export interface ProfilerResponse {
    success: boolean;
    error?: string;
    data?: any;
}

export type SendResponseFunction = (response?: ProfilerResponse) => void;

export type ProfilerState = "IDLE" | "RUNNING" | "LOADING" | "RESULTS_READY";

export type EnergyBreakdown = {
    total: number;
    frontend: number;
    backend: number;
    database: number;
};

export type Duration = {
    startTime: number; // nano timestamp
    endTime: number; // nano timestamp
};

export type CoarseResponse = {
    type: "coarse-grained";
    traceId: string;
    energy: EnergyBreakdown;
    duration: Duration;
};

export type DatabaseQuery = {
    spanId: string;
    statement: string;
    energy: number;
};

export type Backend = {
    name: string;
    route: string;
    energy: EnergyBreakdown;
    databaseQueries: DatabaseQuery[];
};

export type HttpRequest = {
    spanId: string;
    method: "GET" | "POST" | "PUT" | "DELETE" | "PATCH";
    url: string;
    startTime: number; // nano timestamp
    endTime: number; // nano timestamp
    backend: Backend;
};

export type UserEvent = {
    spanId: string;
    eventType: string;
    target: string;
    timestamp: number; // nano timestamp
    energy: EnergyBreakdown;
    httpRequests: HttpRequest[];
};

export type FineResponse = {
    type: "fine-grained";
    traceId: string;
    energy: EnergyBreakdown;
    duration: Duration;
    userEvents: UserEvent[];
};

export type TraceabilityResponse = CoarseResponse | FineResponse;
