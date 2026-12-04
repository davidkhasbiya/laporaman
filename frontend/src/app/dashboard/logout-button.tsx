"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { LogOut, LoaderCircle } from "lucide-react";
import { createClient } from "../../lib/supabase/client";

export default function LogoutButton({ showLabel = false }: { showLabel?: boolean }) {
  const router = useRouter();
  const [isLoading, setIsLoading] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  async function signOut() {
    setIsLoading(true);
    setErrorMessage(null);

    try {
      const { error } = await createClient().auth.signOut();
      if (error) {
        setErrorMessage("Belum bisa keluar. Silakan coba lagi.");
        setIsLoading(false);
        return;
      }

      router.replace("/login");
      router.refresh();
    } catch {
      setErrorMessage("Belum bisa keluar. Silakan coba lagi.");
      setIsLoading(false);
    }
  }

  return (
    <div className="dashboard-logout">
      <button
        aria-label="Keluar dari akun"
        className={`dashboard-logout-button${showLabel ? " dashboard-nav-logout-button" : ""}`}
        disabled={isLoading}
        onClick={signOut}
        type="button"
      >
        {isLoading ? (
          <LoaderCircle className="auth-spinner" size={18} />
        ) : (
          <LogOut size={18} />
        )}
        {showLabel && <span>Keluar</span>}
      </button>
      {errorMessage && <span className="dashboard-logout-error" role="alert">{errorMessage}</span>}
    </div>
  );
}
