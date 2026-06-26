import { useRouteError, isRouteErrorResponse } from "react-router-dom";
import { AlertCircle } from "lucide-react";
import { MainLayout } from "./Layout.jsx";

export function ErrorBoundary() {
  const error = useRouteError();
  console.error("Route error:", error);

  let errorMessage = "An unexpected error occurred.";
  if (isRouteErrorResponse(error)) {
    errorMessage = error.data || error.statusText;
  } else if (error instanceof Error) {
    errorMessage = error.message;
  }

  return (
    <MainLayout>
      <div className="flex h-full items-center justify-center p-6">
        <div className="max-w-md w-full p-8 border border-border bg-card rounded-xl shadow-lg text-center">
          <div className="mx-auto w-16 h-16 bg-destructive/10 text-destructive rounded-full flex items-center justify-center mb-6">
            <AlertCircle size={32} />
          </div>
          <h1 className="text-2xl font-bold text-foreground mb-4">Oops! Something went wrong.</h1>
          <p className="text-muted-foreground mb-6">
            We've encountered an unexpected error. Our team has been notified.
          </p>
          <div className="bg-destructive/5 border border-destructive/20 rounded p-4 text-left overflow-x-auto text-sm text-destructive font-mono">
            {errorMessage}
          </div>
          <button 
            onClick={() => window.location.href = '/'}
            className="mt-8 px-6 py-2 bg-primary text-primary-foreground rounded hover:bg-primary/90 transition-colors font-medium"
          >
            Return to Dashboard
          </button>
        </div>
      </div>
    </MainLayout>
  );
}
