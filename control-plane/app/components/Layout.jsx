/**
 * Main Layout Wrapper
 */

import { Sidebar } from "./Sidebar.jsx";
import { Bell, Search, Settings } from "lucide-react";

export function MainLayout({ children }) {
  return (
    <div className="flex h-screen bg-background text-foreground font-sans">
      <Sidebar />
      <div className="flex-1 flex flex-col overflow-hidden">
        {/* Topbar */}
        <header className="h-16 flex-shrink-0 border-b border-border bg-card/50 backdrop-blur-md flex items-center justify-between px-6 z-10">
          <div className="flex items-center bg-secondary/50 border border-border rounded-full px-4 py-1.5 w-64 focus-within:ring-1 focus-within:ring-primary focus-within:border-primary transition-all">
            <Search size={16} className="text-muted-foreground mr-2" />
            <input 
              type="text" 
              placeholder="Search..." 
              className="bg-transparent border-none outline-none text-sm w-full text-foreground placeholder:text-muted-foreground" 
            />
          </div>
          <div className="flex items-center gap-4">
            <button className="p-2 rounded-full hover:bg-secondary text-muted-foreground hover:text-foreground transition-colors relative">
              <Bell size={18} />
              <span className="absolute top-1.5 right-1.5 w-2 h-2 bg-primary rounded-full"></span>
            </button>
            <button className="p-2 rounded-full hover:bg-secondary text-muted-foreground hover:text-foreground transition-colors">
              <Settings size={18} />
            </button>
            <div className="w-8 h-8 rounded-full bg-primary/20 border border-primary/30 flex items-center justify-center text-primary font-bold text-sm">
              AD
            </div>
          </div>
        </header>
        
        <main className="flex-1 overflow-auto p-8">{children}</main>
      </div>
    </div>
  );
}
