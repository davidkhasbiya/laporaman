"use client";

import { useEffect, useState, type MouseEvent } from "react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import {
  ClipboardList,
  FileSearch,
  Flag,
  LayoutDashboard,
  Menu,
  Search,
  ShieldAlert,
  ShieldCheck,
  UserRound,
  X,
  type LucideIcon,
} from "lucide-react";
import LogoutButton from "./logout-button";

type DashboardRole = "masyarakat" | "investigator";

type DashboardNavigationProps = {
  dashboardPath: string;
  displayName?: string;
  email?: string;
  role: DashboardRole;
  activeItem: string;
};

type NavigationItem = {
  id: string;
  href: string;
  label: string;
  icon: LucideIcon;
};

export default function DashboardNavigation({
  dashboardPath,
  displayName,
  email,
  role,
  activeItem,
}: DashboardNavigationProps) {
  const pathname = usePathname();
  const router = useRouter();
  const [isMenuOpen, setIsMenuOpen] = useState(false);
  const [currentHash, setCurrentHash] = useState("");
  const isCommunity = role === "masyarakat";
  const navigationItems: NavigationItem[] = isCommunity
    ? [
        { id: "dashboard", href: dashboardPath, label: "Dashboard", icon: LayoutDashboard },
        {
          id: "check",
          href: "/dashboard/masyarakat/periksa",
          label: "Periksa Website",
          icon: Search,
        },
        {
          id: "report",
          href: "/dashboard/masyarakat/laporkan",
          label: "Laporkan Website",
          icon: Flag,
        },
        {
          id: "tracking",
          href: "/dashboard/masyarakat/lacak",
          label: "Lacak Laporan",
          icon: FileSearch,
        },
        {
          id: "my-reports",
          href: "/dashboard/masyarakat/laporan",
          label: "Laporan Saya",
          icon: ClipboardList,
        },
        { id: "profile", href: "/dashboard/masyarakat/profil", label: "Profil", icon: UserRound },
      ]
    : [
        { id: "dashboard", href: dashboardPath, label: "Dashboard", icon: LayoutDashboard },
        {
          id: "reports",
          href: "/dashboard/investigator/laporan",
          label: "Daftar Laporan",
          icon: Flag,
        },
        {
          id: "candidates",
          href: "/dashboard/investigator/kandidat",
          label: "Kandidat Website",
          icon: ShieldAlert,
        },
        { id: "profile", href: "/dashboard/investigator/profil", label: "Profil", icon: UserRound },
      ];

  useEffect(() => {
    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") setIsMenuOpen(false);
    }

    function handleHashChange() {
      setCurrentHash(window.location.hash.slice(1));
    }

    handleHashChange();
    window.addEventListener("keydown", handleKeyDown);
    window.addEventListener("hashchange", handleHashChange);
    return () => {
      window.removeEventListener("keydown", handleKeyDown);
      window.removeEventListener("hashchange", handleHashChange);
    };
  }, []);

  function closeMenu() {
    setIsMenuOpen(false);
  }

  function navigate(event: MouseEvent<HTMLAnchorElement>, href: string) {
    closeMenu();
    if (
      event.defaultPrevented
      || event.button !== 0
      || event.metaKey
      || event.ctrlKey
      || event.shiftKey
      || event.altKey
    ) {
      return;
    }

    event.preventDefault();
    router.push(href);
  }

  const activeNavigationItem = navigationItems.find(({ href }) => {
    const [targetPath, targetHash] = href.split("#");
    const matchesPath = pathname === targetPath
      || (
        targetPath !== dashboardPath
        && !targetHash
        && pathname.startsWith(`${targetPath}/`)
      );
    return matchesPath && (!targetHash || currentHash === targetHash);
  })?.id ?? (
    pathname === dashboardPath || pathname.startsWith(`${dashboardPath}/`)
      ? activeItem
      : ""
  );

  return (
    <>
      <header className="dashboard-mobile-header">
        <Link className="dashboard-brand" href={dashboardPath} onClick={closeMenu}>
          <span className="auth-brand-mark"><ShieldCheck size={21} /></span>
          <span>Lapor<span className="brand-accent">Aman</span></span>
        </Link>
        <button
          aria-controls="dashboard-sidebar"
          aria-expanded={isMenuOpen}
          aria-label={isMenuOpen ? "Tutup menu navigasi" : "Buka menu navigasi"}
          className="dashboard-mobile-menu-button"
          onClick={() => setIsMenuOpen((open) => !open)}
          type="button"
        >
          {isMenuOpen ? <X size={20} /> : <Menu size={20} />}
          <span>Menu</span>
        </button>
      </header>
      <aside
        className={`dashboard-sidebar${isMenuOpen ? " is-open" : ""}`}
        id="dashboard-sidebar"
      >
        <Link className="dashboard-brand dashboard-sidebar-brand" href={dashboardPath}>
          <span className="auth-brand-mark"><ShieldCheck size={21} /></span>
          <span>Lapor<span className="brand-accent">Aman</span></span>
        </Link>
        <p className="dashboard-nav-label">MENU</p>
        <nav className="dashboard-nav" aria-label="Navigasi dashboard">
          {navigationItems.map(({ id, href, label, icon: Icon }) => (
            <Link
              aria-current={activeNavigationItem === id ? "page" : undefined}
              className={`dashboard-nav-link${activeNavigationItem === id ? " active" : ""}`}
              href={href}
              key={id}
              onClick={(event) => navigate(event, href)}
            >
              <Icon size={18} /> {label}
            </Link>
          ))}
          <LogoutButton showLabel />
        </nav>
        <div className="dashboard-account">
          <span className="dashboard-account-icon"><UserRound size={18} /></span>
          <span className="dashboard-account-copy">
            <strong>{displayName || (isCommunity ? "Masyarakat" : "Investigator")}</strong>
            <small>{email || "Akun LaporAman"}</small>
          </span>
        </div>
      </aside>
      {isMenuOpen && (
        <button
          aria-label="Tutup menu navigasi"
          className="dashboard-drawer-backdrop"
          onClick={closeMenu}
          type="button"
        />
      )}
    </>
  );
}
