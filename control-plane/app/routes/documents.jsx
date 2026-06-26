/**
 * Documents Management Page
 */

import { useEffect, useState } from "react";
import { MainLayout } from "../components/Layout.jsx";
import { getAPIClient } from "../api/index.js";
import { RefreshCw, Trash2, AlertCircle } from "lucide-react";

export default function DocumentsPage() {
  const api = getAPIClient();
  const [documents, setDocuments] = useState([]);
  const [isLoading, setIsLoading] = useState(true);
  const [filter, setFilter] = useState("all");

  useEffect(() => {
    loadDocuments();
  }, []);

  const loadDocuments = async () => {
    try {
      setIsLoading(true);
      // Mock data
      setDocuments([
        {
          id: "doc1",
          name: "Technical Spec.pdf",
          status: "completed",
          user: "john@example.com",
          uploaded: "2024-06-23",
          processingTime: 45,
          size: "2.4 MB",
        },
        {
          id: "doc2",
          name: "Medical Notes.docx",
          status: "processing",
          user: "jane@example.com",
          uploaded: "2024-06-23",
          processingTime: 12,
          size: "1.1 MB",
        },
        {
          id: "doc3",
          name: "Legal Brief.pdf",
          status: "failed",
          user: "bob@example.com",
          uploaded: "2024-06-22",
          processingTime: 0,
          size: "3.8 MB",
        },
      ]);
    } catch (error) {
      console.error("Error loading documents:", error);
    } finally {
      setIsLoading(false);
    }
  };

  const handleRetry = async (docId) => {
    try {
      // await api.retryDocument(docId);
      alert("Retry queued (mock)");
      loadDocuments();
    } catch (error) {
      console.error("Error retrying document:", error);
    }
  };

  const handleDelete = async (docId) => {
    if (!window.confirm("Delete this document?")) return;
    try {
      // await api.deleteDocument(docId);
      alert("Document deleted (mock)");
      loadDocuments();
    } catch (error) {
      console.error("Error deleting document:", error);
    }
  };

  const getStatusColor = (status) => {
    switch (status) {
      case "completed":
        return "bg-primary/10 text-primary";
      case "processing":
        return "bg-secondary text-secondary-foreground";
      case "failed":
        return "bg-destructive/10 text-destructive";
      default:
        return "bg-muted text-muted-foreground";
    }
  };

  const filtered = documents.filter((doc) =>
    filter === "all" ? true : doc.status === filter,
  );

  return (
    <MainLayout>
      <div className="max-w-7xl mx-auto">
        {/* Header */}
        <div className="mb-6">
          <h1 className="text-3xl font-bold text-foreground">Documents</h1>
          <p className="text-muted-foreground">Monitor document processing status</p>
        </div>

        {/* Filters */}
        <div className="bg-card border border-border rounded-lg p-4 mb-6 flex gap-2">
          {["all", "processing", "completed", "failed"].map((status) => (
            <button
              key={status}
              onClick={() => setFilter(status)}
              className={`px-4 py-2 rounded-lg font-medium transition-colors ${
                filter === status
                  ? "bg-primary text-primary-foreground"
                  : "bg-secondary text-secondary-foreground hover:bg-muted"
              }`}
            >
              {status.charAt(0).toUpperCase() + status.slice(1)}
            </button>
          ))}
        </div>

        {/* Documents Table */}
        <div className="bg-card border border-border rounded-lg overflow-hidden">
          {isLoading ? (
            <div className="p-8 text-center">
              <div className="inline-block h-8 w-8 animate-spin rounded-full border-4 border-secondary border-r-primary"></div>
              <p className="mt-2 text-muted-foreground">Loading documents...</p>
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full">
                <thead className="bg-secondary border-b border-border">
                  <tr>
                    <th className="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase">
                      File
                    </th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase">
                      Status
                    </th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase">
                      Uploaded By
                    </th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase">
                      Date
                    </th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-muted-foreground uppercase">
                      Actions
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-border">
                  {filtered.map((doc) => (
                    <tr
                      key={doc.id}
                      className="hover:bg-secondary/50 transition-colors"
                    >
                      <td className="px-6 py-4">
                        <div>
                          <p className="font-medium text-foreground">
                            {doc.name}
                          </p>
                          <p className="text-sm text-muted-foreground">{doc.size}</p>
                        </div>
                      </td>
                      <td className="px-6 py-4">
                        <span
                          className={`px-3 py-1 rounded-full text-xs font-semibold ${getStatusColor(
                            doc.status,
                          )}`}
                        >
                          {doc.status}
                        </span>
                      </td>
                      <td className="px-6 py-4 text-sm text-muted-foreground">
                        {doc.user}
                      </td>
                      <td className="px-6 py-4 text-sm text-muted-foreground">
                        {doc.uploaded}
                      </td>
                      <td className="px-6 py-4">
                        <div className="flex items-center gap-2">
                          {doc.status === "failed" && (
                            <button
                              onClick={() => handleRetry(doc.id)}
                              className="p-1 text-primary hover:bg-primary/10 rounded"
                              title="Retry processing"
                            >
                              <RefreshCw size={18} />
                            </button>
                          )}
                          <button
                            onClick={() => handleDelete(doc.id)}
                            className="p-1 text-destructive hover:bg-destructive/10 rounded"
                            title="Delete document"
                          >
                            <Trash2 size={18} />
                          </button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>
    </MainLayout>
  );
}
