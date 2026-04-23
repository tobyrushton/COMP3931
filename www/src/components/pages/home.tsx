import type { FC } from "react"
import { useState, useEffect } from "react"
import { Layout } from "../layouts/layout"
import { DAG } from "../dag"
import type { Schema } from "@/lib/schema"
import { getSchema } from "@/lib/client"

const HomePage: FC = () => {
    const [schema, setSchema] = useState<Schema>()

    useEffect(() => {
        const fetchSchema = async () => {
            const data = await getSchema()
            setSchema(data)
        }
        fetchSchema()
    }, [])

    return (
        <Layout>
            { schema && <DAG schema={schema} /> }
        </Layout>
    )
}

export default HomePage