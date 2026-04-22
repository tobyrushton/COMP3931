import type { FC } from "react"
import { useEffect, useState } from "react"
import { Layout } from "../layouts/layout"
import type { Schema } from "../../lib/schema"
import { getSchema } from "@/lib/client"
import { DAG } from "../dag"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "../ui/tabs"

interface RunPageProps {
    id: string
}

const RunPage: FC<RunPageProps> = ({ id }) => {
    const [schema, setSchema] = useState<Schema>()

    useEffect(() => {
        const fetchSchema = async () => {
            const data = await getSchema()
            setSchema(data)
        }
        fetchSchema()
    }, [])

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
                    {schema && <DAG schema={schema} />} 
                </TabsContent>
            </Tabs>
        </Layout>
    )
}

export default RunPage