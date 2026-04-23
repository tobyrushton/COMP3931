import type { FC, PropsWithChildren } from "react"
import { useEffect, useState } from "react"
import { AppSidebar } from "../sidebar"
import { SidebarProvider, SidebarInset } from "../ui/sidebar"
import { getInvocations } from "@/lib/client"

interface LayoutProps {
    id?: string
}

export const Layout: FC<PropsWithChildren<LayoutProps>> = ({ children, id }) => {
    const [invocations, setInvocations] = useState<string[]>([])
    
    useEffect(() => {
        const fetchInvocations = async () => {
            const data = await getInvocations()
            setInvocations(data)
        }
        fetchInvocations()
    }, [])

    return (
        <div>
            <SidebarProvider>
                <AppSidebar invocations={invocations} currentInvocation={id}/>
                <SidebarInset>
                    {children}
                </SidebarInset>
            </SidebarProvider>
        </div>
    )
}