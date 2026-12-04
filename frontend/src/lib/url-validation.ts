export const MAX_COMPETITION_URL_LENGTH = 300;

export type UrlValidationResult =
    | { valid: true; url: string }
    | { valid: false; message: string };

function isIpAddress(hostname: string): boolean {
    return /^(?:\d{1,3}\.){3}\d{1,3}$/.test(hostname)
        || (hostname.startsWith("[") && hostname.endsWith("]"));
}

function isValidDomain(hostname: string): boolean {
    const labels = hostname.split(".");
    if (hostname.length > 253 || labels.length < 2) return false;
    if (labels.some((label) => (
        label.length === 0
        || label.length > 63
        || !/^[a-z0-9](?:[a-z0-9-]*[a-z0-9])?$/.test(label)
    ))) {
        return false;
    }

    const lastLabel = labels[labels.length - 1];
    return lastLabel.startsWith("xn--") || /[a-z]/.test(lastLabel);
}

export function validateWebsiteUrl(value: string): UrlValidationResult {
    const url = value.trim();

    if (!url) {
        return { valid: false, message: "Masukkan alamat website yang ingin diperiksa." };
    }

    if (Array.from(url).length > MAX_COMPETITION_URL_LENGTH) {
        return { valid: false, message: "Alamat website maksimal 300 karakter." };
    }

    if (/\s/.test(url)) {
        return { valid: false, message: "Alamat tidak boleh mengandung spasi." };
    }
    if (url.includes("\\")) {
        return { valid: false, message: "Format alamat website belum valid. Periksa kembali alamatnya." };
    }

    if (!/^https?:\/\//i.test(url)) {
        return { valid: false, message: "Gunakan alamat lengkap yang diawali http:// atau https://." };
    }

    let parsedUrl: URL;
    try {
        parsedUrl = new URL(url);
    } catch {
        return { valid: false, message: "Format alamat website belum valid. Periksa kembali alamatnya." };
    }

    if (parsedUrl.protocol !== "http:" && parsedUrl.protocol !== "https:") {
        return { valid: false, message: "Hanya alamat dengan protokol HTTP atau HTTPS yang dapat diperiksa." };
    }

    const authority = url.match(/^https?:\/\/([^/?#]*)/i)?.[1] ?? "";
    if (parsedUrl.username || parsedUrl.password || authority.includes("@")) {
        return { valid: false, message: "Alamat website tidak boleh berisi nama pengguna atau kata sandi." };
    }

    const hostname = parsedUrl.hostname.toLowerCase().replace(/\.$/, "");
    if (hostname === "localhost" || hostname.endsWith(".localhost")) {
        return { valid: false, message: "Alamat localhost tidak dapat diperiksa." };
    }

    if (isIpAddress(hostname)) {
        return { valid: false, message: "Masukkan nama domain, bukan alamat IP." };
    }

    if (authority.includes(":")) {
        return { valid: false, message: "Alamat website tidak boleh menyertakan port." };
    }

    if (!parsedUrl.hostname || !isValidDomain(hostname)) {
        return { valid: false, message: "Masukkan nama domain yang valid." };
    }

    return { valid: true, url };
}