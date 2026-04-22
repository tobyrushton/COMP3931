import type { FC } from "react"
import { Sidebar, SidebarProvider, SidebarHeader, SidebarFooter, SidebarContent, SidebarGroup, SidebarGroupLabel, SidebarGroupContent, SidebarMenu, SidebarMenuItem, SidebarMenuButton } from "@/components/ui/sidebar"

interface SidebarProps {
    invocations: string[]
    currentInvocation?: string
}

export const AppSidebar: FC<SidebarProps> = ({ invocations, currentInvocation }) => {
    return (
        <SidebarProvider>
            <Sidebar>
                <SidebarHeader>
                    <h1 className="text-2xl font-semibold">View Logs</h1>
                </SidebarHeader>
                <SidebarContent>
                    <SidebarGroup>
                        <SidebarGroupLabel>Invocation</SidebarGroupLabel>
                        <SidebarGroupContent>
                            <SidebarMenu>
                                {invocations.map((invocation) => (
                                    <SidebarMenuItem key={invocation} value={invocation}>
                                        <SidebarMenuButton asChild isActive={invocation === currentInvocation}>
                                            <a href={`/run/${invocation}`}>{invocation}</a>
                                        </SidebarMenuButton>
                                    </SidebarMenuItem>
                                ))}
                            </SidebarMenu>
                        </SidebarGroupContent>
                    </SidebarGroup>
                </SidebarContent>
                <SidebarFooter />
            </Sidebar>
        </SidebarProvider>
    )
}