import type { Schema } from "@/lib/schema"
import type { FC } from "react"
import { Background, ReactFlow } from '@xyflow/react'
import type { Edge, Node } from '@xyflow/react'
import dagre from "dagre"
import '@xyflow/react/dist/style.css'

interface DAGProps {
    schema: Schema
    logs?: object[]
}

export const DAG: FC<DAGProps> = ({ schema, logs }) => {
    const dagreGraph = new dagre.graphlib.Graph()
    dagreGraph.setDefaultEdgeLabel(() => ({}))
    dagreGraph.setGraph({ 
        rankdir: 'TB',
    })

    const initNodes = getNodes(schema, logs)
    const edges = getEdges(schema, logs)

    initNodes.forEach(node => {
        dagreGraph.setNode(node.id, { width: 100, height: 50 })
    })

    edges.forEach(edge => {
        dagreGraph.setEdge(edge.source, edge.target)
    })

    dagre.layout(dagreGraph)

    const nodes = initNodes.map(node => {
        const dagreNode = dagreGraph.node(node.id)
        return {
            ...node,
            position: {
                x: dagreNode.x - 50,
                y: dagreNode.y - 25,
            },
            width: dagreNode.width,
            height: dagreNode.height,
        }
    })


    return (
        <ReactFlow
            className="w-full h-full"
            nodes={nodes}
            edges={edges}
            fitView
        >
            <Background />
        </ReactFlow>
    )
}

const getEdges = (schema: Schema, logs?: object[]): Edge[] => { 
    const edges: Edge[] = []
    if (logs) {
        const taskSet = new Set<string>()

        logs.forEach(log => {
            const logMap = new Map(Object.entries(log))
            const id = logMap.get("id") as string
            if (id) {
                taskSet.add(id)
            }
        })

        taskSet.forEach(taskId => {
            const [task, ...rawPath] = taskId.split(":")
            let path = rawPath.join(":")

            const taskConfig = schema.tasks.find(t => t.id === task)?.config
            const successors = taskConfig?.successors || []

            successors.forEach(successorId => {
                let found = false

                for (; path.length >= 0; path = path.split(":").slice(0, -1).join(":")) {
                    const successorPath = path.length > 0 ? `${successorId}:${path}` : successorId
                    if (taskSet.has(successorPath)) {
                        edges.push({
                            id: `${taskId}-${successorPath}`,
                            source: taskId,
                            target: successorPath
                        })
                        found = true
                        break
                    }
                    if (path.length === 0) {
                        break
                    }
                }

                if (!found) {
                    const successorPath = path.length > 0 ? `${successorId}:${path}` : successorId
                    taskSet.forEach(otherTaskId => {
                        if (otherTaskId.startsWith(`${successorPath}:`)) {
                            edges.push({
                                id: `${taskId}-${otherTaskId}`,
                                source: taskId,
                                target: otherTaskId
                            })
                        }
                    })
                }
            })
        })

        return edges
    }

    schema.tasks.forEach(task => {
        task.config.successors?.forEach(successorId => {
            edges.push({
                id: `${task.id}-${successorId}`,
                source: task.id,
                target: successorId
            })
        })
    })
    return edges
}

const getNodes = (schema: Schema, logs?: object[]): Node[] => {
    if (logs) {
       const nodes: Node[] = [] 
       logs.forEach(log => {
            const logMap = new Map(Object.entries(log))
            const id = logMap.get("id") as string
            if (id) {
                nodes.push({
                    id,
                    data: { label: id },
                    position: { x: 0, y: 0 },
                    connectable: false,
                })
            }
       })
        return nodes
    }
    return schema.tasks.map(task => ({
        id: task.id,
        data: { label: task.id },
        position: { x: 0, y: 0 },
        connectable: false,
    }))
}