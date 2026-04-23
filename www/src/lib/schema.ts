/* eslint-disable */
// To parse this data:
//
//   import { Convert, Schema } from "./file";
//
//   const schema = Convert.toSchema(json);
//
// These functions will throw an error if the JSON doesn't
// match the expected interface, even if the JSON is valid.

export interface Schema {
    /**
     * Configuration for the workflow
     */
    config: SchemaConfig;
    /**
     * Unique identifier for the workflow
     */
    id: string;
    /**
     * Individual step in the workflow
     */
    tasks: Task[];
    [property: string]: any;
}

/**
 * Configuration for the workflow
 */
export interface SchemaConfig {
    /**
     * The cloud provider to deploy the workflow bucket in
     */
    bucket: Bucket;
    /**
     * Configuration for the execution container
     */
    container: Container;
    /**
     * Cloud region to deploy the workflow in
     */
    region: Region;
    [property: string]: any;
}

/**
 * The cloud provider to deploy the workflow bucket in
 *
 * The cloud provider for the container tasks
 *
 * The cloud provider for the task
 */
export enum Bucket {
    Aws = "aws",
    Gcp = "gcp",
}

/**
 * Configuration for the execution container
 */
export interface Container {
    /**
     * The cloud provider for the container tasks
     */
    cloud: Bucket;
    /**
     * CPU resources to allocate to the container
     */
    cpu: string;
    /**
     * Memory allocation for container tasks in MB
     */
    memory: number;
    [property: string]: any;
}

/**
 * Cloud region to deploy the workflow in
 */
export interface Region {
    aws?: string;
    gcp?: string;
    [property: string]: any;
}

export interface Task {
    /**
     * Configuration for the task
     */
    config: TaskConfig;
    /**
     * Unique identifier for the task
     */
    id: string;
    /**
     * List of input variables consumed by the task
     */
    inputs?: Input[];
    /**
     * List of output variables produced by the task
     */
    outputs?: Output[];
    /**
     * The type of task to execute
     */
    type: TaskType;
    [property: string]: any;
}

/**
 * Configuration for the task
 */
export interface TaskConfig {
    /**
     * The cloud provider for the task
     */
    cloud: Bucket;
    /**
     * If the task should follow on from a previous scatter operation
     */
    follow?: string;
    /**
     * Memory allocation for the task in MB
     */
    memory: number;
    /**
     * Define the output that a scatter should be based on
     */
    scatter?: Scatter;
    /**
     * Whether this task is a starting point in the workflow
     */
    start?: boolean;
    /**
     * List of task IDs that should be executed after this task
     */
    successors?: string[];
    /**
     * Path to the function handler
     */
    handler?: string;
    /**
     * The runtime environment for the task
     */
    runtime?: string;
    /**
     * Maximum execution time for the function in seconds
     */
    timeout?: number;
    /**
     * Path to the build context for the container image
     */
    context?: string;
    /**
     * CPU resources to allocate for the container
     */
    cpu?: string;
    /**
     * Path to the Dockerfile relative to the context
     */
    dockerfile?: string;
    [property: string]: any;
}

/**
 * Define the output that a scatter should be based on
 */
export interface Scatter {
    /**
     * ID of the output variable to scatter on
     */
    output_id: string;
    /**
     * ID of the task that produces the output to scatter on
     */
    task_id: string;
    [property: string]: any;
}

export interface Input {
    /**
     * Identifier of the output variable from a previous task that is consumed as input
     */
    output_id: string;
    /**
     * Identifier used to reference this input variable
     */
    task_id: string;
    [property: string]: any;
}

export interface Output {
    /**
     * Identifier used to reference this output in downstream scatter fields
     */
    id: string;
    /**
     * The type of the output value
     */
    type: OutputType;
    [property: string]: any;
}

/**
 * The type of the output value
 */
export enum OutputType {
    Array = "array",
    Boolean = "boolean",
    Float = "float",
    Integer = "integer",
    Object = "object",
    String = "string",
}

/**
 * The type of task to execute
 */
export enum TaskType {
    Container = "container",
    Function = "function",
}

// Converts JSON strings to/from your types
// and asserts the results of JSON.parse at runtime
export class Convert {
    public static toSchema(json: string): Schema {
        return cast(JSON.parse(json), r("Schema"));
    }

    public static schemaToJson(value: Schema): string {
        return JSON.stringify(uncast(value, r("Schema")), null, 2);
    }
}

function invalidValue(typ: any, val: any, key: any, parent: any = ''): never {
    const prettyTyp = prettyTypeName(typ);
    const parentText = parent ? ` on ${parent}` : '';
    const keyText = key ? ` for key "${key}"` : '';
    throw Error(`Invalid value${keyText}${parentText}. Expected ${prettyTyp} but got ${JSON.stringify(val)}`);
}

function prettyTypeName(typ: any): string {
    if (Array.isArray(typ)) {
        if (typ.length === 2 && typ[0] === undefined) {
            return `an optional ${prettyTypeName(typ[1])}`;
        } else {
            return `one of [${typ.map(a => { return prettyTypeName(a); }).join(", ")}]`;
        }
    } else if (typeof typ === "object" && typ.literal !== undefined) {
        return typ.literal;
    } else {
        return typeof typ;
    }
}

function jsonToJSProps(typ: any): any {
    if (typ.jsonToJS === undefined) {
        const map: any = {};
        typ.props.forEach((p: any) => map[p.json] = { key: p.js, typ: p.typ });
        typ.jsonToJS = map;
    }
    return typ.jsonToJS;
}

function jsToJSONProps(typ: any): any {
    if (typ.jsToJSON === undefined) {
        const map: any = {};
        typ.props.forEach((p: any) => map[p.js] = { key: p.json, typ: p.typ });
        typ.jsToJSON = map;
    }
    return typ.jsToJSON;
}

function transform(val: any, typ: any, getProps: any, key: any = '', parent: any = ''): any {
    function transformPrimitive(typ: string, val: any): any {
        if (typeof typ === typeof val) return val;
        return invalidValue(typ, val, key, parent);
    }

    function transformUnion(typs: any[], val: any): any {
        // val must validate against one typ in typs
        const l = typs.length;
        for (let i = 0; i < l; i++) {
            const typ = typs[i];
            try {
                return transform(val, typ, getProps);
            } catch (_) {}
        }
        return invalidValue(typs, val, key, parent);
    }

    function transformEnum(cases: string[], val: any): any {
        if (cases.indexOf(val) !== -1) return val;
        return invalidValue(cases.map(a => { return l(a); }), val, key, parent);
    }

    function transformArray(typ: any, val: any): any {
        // val must be an array with no invalid elements
        if (!Array.isArray(val)) return invalidValue(l("array"), val, key, parent);
        return val.map(el => transform(el, typ, getProps));
    }

    function transformDate(val: any): any {
        if (val === null) {
            return null;
        }
        const d = new Date(val);
        if (isNaN(d.valueOf())) {
            return invalidValue(l("Date"), val, key, parent);
        }
        return d;
    }

    function transformObject(props: { [k: string]: any }, additional: any, val: any): any {
        if (val === null || typeof val !== "object" || Array.isArray(val)) {
            return invalidValue(l(ref || "object"), val, key, parent);
        }
        const result: any = {};
        Object.getOwnPropertyNames(props).forEach(key => {
            const prop = props[key];
            const v = Object.prototype.hasOwnProperty.call(val, key) ? val[key] : undefined;
            result[prop.key] = transform(v, prop.typ, getProps, key, ref);
        });
        Object.getOwnPropertyNames(val).forEach(key => {
            if (!Object.prototype.hasOwnProperty.call(props, key)) {
                result[key] = transform(val[key], additional, getProps, key, ref);
            }
        });
        return result;
    }

    if (typ === "any") return val;
    if (typ === null) {
        if (val === null) return val;
        return invalidValue(typ, val, key, parent);
    }
    if (typ === false) return invalidValue(typ, val, key, parent);
    let ref: any = undefined;
    while (typeof typ === "object" && typ.ref !== undefined) {
        ref = typ.ref;
        typ = typeMap[typ.ref];
    }
    if (Array.isArray(typ)) return transformEnum(typ, val);
    if (typeof typ === "object") {
        return typ.hasOwnProperty("unionMembers") ? transformUnion(typ.unionMembers, val)
            : typ.hasOwnProperty("arrayItems")    ? transformArray(typ.arrayItems, val)
            : typ.hasOwnProperty("props")         ? transformObject(getProps(typ), typ.additional, val)
            : invalidValue(typ, val, key, parent);
    }
    // Numbers can be parsed by Date but shouldn't be.
    if (typ === Date && typeof val !== "number") return transformDate(val);
    return transformPrimitive(typ, val);
}

function cast<T>(val: any, typ: any): T {
    return transform(val, typ, jsonToJSProps);
}

function uncast<T>(val: T, typ: any): any {
    return transform(val, typ, jsToJSONProps);
}

function l(typ: any) {
    return { literal: typ };
}

function a(typ: any) {
    return { arrayItems: typ };
}

function u(...typs: any[]) {
    return { unionMembers: typs };
}

function o(props: any[], additional: any) {
    return { props, additional };
}

function m(additional: any) {
    return { props: [], additional };
}

function r(name: string) {
    return { ref: name };
}

const typeMap: any = {
    "Schema": o([
        { json: "config", js: "config", typ: r("SchemaConfig") },
        { json: "id", js: "id", typ: "" },
        { json: "tasks", js: "tasks", typ: a(r("Task")) },
    ], "any"),
    "SchemaConfig": o([
        { json: "bucket", js: "bucket", typ: r("Bucket") },
        { json: "container", js: "container", typ: r("Container") },
        { json: "region", js: "region", typ: r("Region") },
    ], "any"),
    "Container": o([
        { json: "cloud", js: "cloud", typ: r("Bucket") },
        { json: "cpu", js: "cpu", typ: "" },
        { json: "memory", js: "memory", typ: 0 },
    ], "any"),
    "Region": o([
        { json: "aws", js: "aws", typ: u(undefined, "") },
        { json: "gcp", js: "gcp", typ: u(undefined, "") },
    ], "any"),
    "Task": o([
        { json: "config", js: "config", typ: r("TaskConfig") },
        { json: "id", js: "id", typ: "" },
        { json: "inputs", js: "inputs", typ: u(undefined, a(r("Input"))) },
        { json: "outputs", js: "outputs", typ: u(undefined, a(r("Output"))) },
        { json: "type", js: "type", typ: r("TaskType") },
    ], "any"),
    "TaskConfig": o([
        { json: "cloud", js: "cloud", typ: r("Bucket") },
        { json: "follow", js: "follow", typ: u(undefined, "") },
        { json: "memory", js: "memory", typ: 0 },
        { json: "scatter", js: "scatter", typ: u(undefined, r("Scatter")) },
        { json: "start", js: "start", typ: u(undefined, true) },
        { json: "successors", js: "successors", typ: u(undefined, a("")) },
        { json: "handler", js: "handler", typ: u(undefined, "") },
        { json: "runtime", js: "runtime", typ: u(undefined, "") },
        { json: "timeout", js: "timeout", typ: u(undefined, 0) },
        { json: "context", js: "context", typ: u(undefined, "") },
        { json: "cpu", js: "cpu", typ: u(undefined, "") },
        { json: "dockerfile", js: "dockerfile", typ: u(undefined, "") },
    ], "any"),
    "Scatter": o([
        { json: "output_id", js: "output_id", typ: "" },
        { json: "task_id", js: "task_id", typ: "" },
    ], "any"),
    "Input": o([
        { json: "output_id", js: "output_id", typ: "" },
        { json: "task_id", js: "task_id", typ: "" },
    ], "any"),
    "Output": o([
        { json: "id", js: "id", typ: "" },
        { json: "type", js: "type", typ: r("OutputType") },
    ], "any"),
    "Bucket": [
        "aws",
        "gcp",
    ],
    "OutputType": [
        "array",
        "boolean",
        "float",
        "integer",
        "object",
        "string",
    ],
    "TaskType": [
        "container",
        "function",
    ],
};
