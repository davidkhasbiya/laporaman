import { Suspense } from "react";
import { SiteHeader } from "../components/landing-interactions";
import { ReportPageContent, ReportPageFallback } from "../components/report-page-content";

type ReportPageProps = {
    searchParams: Promise<{ url?: string | string[] }>;
};

export default function ReportPage({ searchParams }: ReportPageProps) {
    return (
        <>
            <SiteHeader />
            <Suspense fallback={<ReportPageFallback />}>
                <ReportPageContent
                    allowAccountReporting={false}
                    dashboardContext={false}
                    searchParams={searchParams}
                />
            </Suspense>
        </>
    );
}