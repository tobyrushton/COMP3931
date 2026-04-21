import type { FC } from "react"
import { Sidebar, SidebarProvider, SidebarHeader, SidebarFooter, SidebarContent, SidebarGroup } from "@/components/ui/sidebar"
import { Combobox, ComboboxContent, ComboboxEmpty, ComboboxInput, ComboboxItem, ComboboxList } from "./ui/combobox"

export const AppSidebar: FC = () => {
    return (
        <SidebarProvider>
            <Sidebar>
                <SidebarHeader>
                    <Combobox items={["default", "short", "dev"]}>
                        <ComboboxInput placeholder="Select a stack" />
                        <ComboboxContent>
                            <ComboboxEmpty>No stacks found.</ComboboxEmpty>
                            <ComboboxList>
                                {(item) => (
                                    <ComboboxItem key={item} value={item}>
                                        {item}
                                    </ComboboxItem>
                                )}
                            </ComboboxList>
                        </ComboboxContent>
                    </Combobox> 
                </SidebarHeader>
                <SidebarContent>
                    <SidebarGroup />
                    <SidebarGroup />
                </SidebarContent>
                <SidebarFooter />
            </Sidebar>
        </SidebarProvider>
    )
}