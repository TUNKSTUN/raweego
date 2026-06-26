import { Bell, FileText } from "lucide-react";

export default function Dashboard() {
  return (
    <>
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <a
          href="/notifications"
          className="flex items-center gap-2 p-3 rounded-lg bg-secondary hover:bg-muted transition-colors"
        >
          <Bell size={18} className="text-foreground" />
          <div>
            <p className="text-sm font-medium text-foreground">
              Send Notification
            </p>
            <p className="text-xs text-muted-foreground">Broadcast message</p>
          </div>
        </a>
        <a
          href="/documents"
          className="flex items-center gap-2 p-3 rounded-lg bg-secondary hover:bg-muted transition-colors"
        >
          <FileText size={18} className="text-foreground" />
          <div>
            <p className="text-sm font-medium text-foreground">
              Review Documents
            </p>
            <p className="text-xs text-muted-foreground">Processing status</p>
          </div>
        </a>
      </div>
    </>
  );
}
