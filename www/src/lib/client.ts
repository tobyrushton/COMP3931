import { Convert } from "./schema"
import type { Schema } from "./schema"

export const getSchema = async (): Promise<Schema> => {
    const response = await fetch("http://localhost:8080/api/schema")
    if (!response.ok) {
        throw new Error(`Failed to fetch schema: ${response.statusText}`)
    }
    const res = await response.json()
    return Convert.toSchema(res)
}

export const getInvocations = async(): Promise<string[]> => {
    const response = await fetch("http://localhost:8080/api/invocations")
    if (!response.ok) {
        throw new Error(`Failed to fetch invocations: ${response.statusText}`)
    }
    const res = await response.json()
    return res
}

export const getLogs = async(invocationId: string): Promise<string[]> => {
    const response = await fetch(`http://localhost:8080/api/logs/${invocationId}`)
    if (!response.ok) {
        throw new Error(`Failed to fetch logs: ${response.statusText}`)
    }
    const res = await response.json()
    return res
}