import type { FC } from "react"
import { useEffect, useState } from "react"
import { Layout } from "../layouts/layout"
import type { Schema } from "../../lib/schema"
import { getSchema } from "@/lib/client"
import { DAG } from "../dag"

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
            {schema && <DAG schema={schema} />} 
        </Layout>
    )
}

export default RunPage