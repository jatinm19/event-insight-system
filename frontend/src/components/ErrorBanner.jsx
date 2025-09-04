import React from "react";
import { AlertCircle } from "lucide-react";

function ErrorBanner({ message }) {
    if (!message) return null;
    return (
        <div className="error">
            <AlertCircle size={20} />
            <span style={{ marginLeft: "8px" }}>{message}</span>
        </div>
    );
}

export default ErrorBanner;


