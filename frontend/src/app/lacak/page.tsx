import type { Metadata } from "next";
import { SiteHeader } from "../components/landing-interactions";
import { ReportTrackingPageContent } from "../components/report-tracking";

export const metadata: Metadata = {
    title: "Lacak Laporan | LaporAman",
    description: "Pantau perkembangan laporan website yang telah kamu kirimkan menggunakan kode pelacakan.",
};

export default function ReportTrackingPage() {
    return (
        <>
            <SiteHeader />
            <ReportTrackingPageContent />
        </>
    );
}
