import DashboardNavigation from "./dashboard-navigation";

type DashboardShellProps = {
  children: React.ReactNode;
  activeItem?: string;
  displayName?: string;
  email: string | undefined;
  role: "masyarakat" | "investigator";
};

export default function DashboardShell({
  children,
  activeItem = "dashboard",
  displayName,
  email,
  role,
}: DashboardShellProps) {
  const dashboardPath =
    role === "investigator"
      ? "/dashboard/investigator"
      : "/dashboard/masyarakat";

  return (
    <div className="dashboard-layout">
      <DashboardNavigation
        activeItem={activeItem}
        dashboardPath={dashboardPath}
        displayName={displayName}
        email={email}
        role={role}
      />
      <main className="dashboard-main">{children}</main>
    </div>
  );
}
