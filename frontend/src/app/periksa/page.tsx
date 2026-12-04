import { Suspense } from "react";
import { SiteHeader } from "../components/landing-interactions";
import {
    WebsiteCheckingContent,
    WebsiteCheckingFallback,
} from "../components/website-checking-content";

type CheckPageProps = {
    searchParams: Promise<{ url?: string | string[] }>;
};

export default function CheckPage({ searchParams }: CheckPageProps) {
    return (
        <>
            <SiteHeader />
            <Suspense fallback={<WebsiteCheckingFallback />}>
                <WebsiteCheckingContent searchParams={searchParams} />
            </Suspense>
        </>
    );
}