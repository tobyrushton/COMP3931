import type { Schema } from "@/lib/schema"
import type { FC } from "react"
import { Background, ReactFlow, Position } from '@xyflow/react'
import type { Edge, Node, NodeProps } from '@xyflow/react'
import dagre from "dagre"
import '@xyflow/react/dist/style.css'
import { BaseNode, BaseNodeContent } from "./ui/base-node"
import { BaseHandle } from "./ui/base-handle"
import { NodeStatusIndicator } from "./ui/node-status-indicator"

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
    console.log(initNodes)

    initNodes.forEach(node => {
        dagreGraph.setNode(node.id, { width: 150, height: 50 })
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
                x: dagreNode.x - 75,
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
            nodeTypes={{
                base: DefaultNode,
                error: ErrorNode,
                loading: LoadingNode,
                success: SuccessNode,
            }}
        >
            <Background />
        </ReactFlow>
    )
}

interface DefaultNodeProps {
    data: Node['data']
}

const DefaultNode: FC<DefaultNodeProps> = ({ data }) => {
    return (
        <BaseNode className="h-full">
            <BaseNodeContent className="text-center">
                { !data.start && <BaseHandle id="source-1" type="target" position={Position.Top} /> }
                {data.label as string}
                { !data.end && <BaseHandle id="target-1" type="source" position={Position.Bottom} /> }
            </BaseNodeContent>
        </BaseNode>
    )
}

const LoadingNode: FC<NodeProps> = props => {
    return (
        <NodeStatusIndicator status="loading" variant="border">
            <DefaultNode {...props} />
        </NodeStatusIndicator>
    )
}

const SuccessNode: FC<NodeProps> = props => {
    return (
        <NodeStatusIndicator status="success" variant="border">
            <DefaultNode {...props} />
        </NodeStatusIndicator>
    )
}

const ErrorNode: FC<NodeProps> = props => {
    return (
        <NodeStatusIndicator status="error" variant="border">
            <DefaultNode {...props} />
        </NodeStatusIndicator>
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
        const nodes = new Map<string, Node>()
        const taskMap = new Map(schema.tasks.map(task => [task.id, task]))
        logs.forEach(log => {
            const logMap = new Map(Object.entries(log))
            const id = logMap.get("id") as string
            if (id) {
                const [taskId] = id.split(":")
                const task = taskMap.get(taskId)
                nodes.set(id, {
                    id,
                    data: { 
                        label: id, 
                        start: task?.config.start,
                        end: task?.config.successors ? task.config.successors.length === 0 : true,
                    },
                    position: { x: 0, y: 0 },
                    connectable: false,
                    type: 'loading',
                })
            }
        })

        // second pass to determine status of each node
        logs.forEach(log => {
            const logMap = new Map(Object.entries(log))
            const id = logMap.get("id") as string
            if (id) {
                const duration = logMap.get("duration") as number
                if (duration !== undefined) {
                    const node = nodes.get(id)
                    const level = logMap.get("level")
                    if (node) {
                        if (level === "ERROR") {
                            nodes.set(id, { ...node, type: 'error' })
                        } else {
                            if (node.type !== 'error') {
                                nodes.set(id, { ...node, type: 'success' })
                            }
                        }
                    }
                }
            }

        })

        return Array.from(nodes.values())
    }
    return schema.tasks.map(task => ({
        id: task.id,
        data: { 
            label: task.id, 
            start: task.config.start, 
            end: task?.config.successors ? task.config.successors.length === 0 : true,
        },
        position: { x: 0, y: 0 },
        connectable: false,
        type: 'base',
    }))
}