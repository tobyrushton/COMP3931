import type { FC } from "react"
import { useEffect, useState } from "react"
import { Layout } from "../layouts/layout"
import type { Schema } from "../../lib/schema"
import { getSchema, getLogs } from "@/lib/client"
import { DAG } from "../dag"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "../ui/tabs"
import { Textarea } from "../ui/textarea"

const RunPage: FC = () => {
    const [schema, setSchema] = useState<Schema>()
    const [logs, setLogs] = useState<object[]>([])
    const id = new URLSearchParams(window.location.search).get("id") || ""

    useEffect(() => {
        const fetchSchema = async () => {
            const data = await getSchema()
            setSchema(data)
        }

        fetchSchema()
    }, [])

    useEffect(() => {
        const fetchLogs = async () => {
            const data = await getLogs(id)
            setLogs(data)
        }
        fetchLogs()
    }, [id])

    return (
        <Layout id={id}>
            <Tabs defaultValue="dag" className="h-screen">
                <div className="w-[200px] p-4">
                    <TabsList>
                        <TabsTrigger value="dag">Graph</TabsTrigger>
                        <TabsTrigger value="logs">Logs</TabsTrigger>
                    </TabsList>
                </div>
                <TabsContent value="dag">
                    {schema && <DAG schema={schema} logs={logs} />} 
                </TabsContent>
                <TabsContent value="logs" className="h-full p-2">
                    <Textarea 
                        disabled 
                        value={logs.map(log => JSON.stringify(log)).join("\n").concat(logs.map(log => JSON.stringify(log)).join("\n"))}
                        className="h-full resize-none"
                    />
                </TabsContent>
            </Tabs>
        </Layout>
    )
}

export default RunPage