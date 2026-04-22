import type { Schema } from "@/lib/schema"
import type { FC } from "react"
import { Background, ReactFlow } from '@xyflow/react'
import type { Edge, Node } from '@xyflow/react'
import dagre from "dagre"
import '@xyflow/react/dist/style.css'

interface DAGProps {
    schema: Schema
}

export const DAG: FC<DAGProps> = ({ schema }) => {
    const dagreGraph = new dagre.graphlib.Graph()
    dagreGraph.setDefaultEdgeLabel(() => ({}))
    dagreGraph.setGraph({ 
        rankdir: 'TB',
        align: 'UL',
        nodesep: 50,
        ranksep: 50,
        marginx: 20,
        marginy: 20,
    })

    schema.tasks.forEach(task => {
        dagreGraph.setNode(task.id, { width: 100, height: 50 })
    })

    schema.tasks.forEach(task => {
        task.config.successors?.forEach(successorId => {
            dagreGraph.setEdge(task.id, successorId)
        })
    })

    dagre.layout(dagreGraph)

    const initNodes = getNodes(schema)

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

    const edges = getEdges(schema)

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

const getEdges = (schema: Schema): Edge[] => {
    const edges: Edge[] = []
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

const getNodes = (schema: Schema): Node[] => {
    return schema.tasks.map(task => ({
        id: task.id,
        data: { label: task.id },
        position: { x: 0, y: 0 },
        connectable: false,
    }))
}