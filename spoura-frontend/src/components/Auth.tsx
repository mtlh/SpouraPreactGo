import { API_ENDPOINTS } from "../utils/api";

const SESSION_COOKIE = "spoura_session";
// 7 days, matching a typical low-risk storefront session.
const SESSION_MAX_AGE = 60 * 60 * 24 * 7;

async function Auth() {
    const currentCookieVal = getCookiesWithValue(SESSION_COOKIE);

    if (currentCookieVal == null) {
        const session = await NewSession();
        if (session == null) {
            return null;
        }
        setSessionCookie(session);
        return await GetSession(session);
    }

    const user = await GetSession(currentCookieVal);
    if (user != null) {
        return user;
    }

    // The stored key is no longer valid (expired, rotated or forged). Replace
    // it with a fresh one rather than reusing the rejected value.
    const session = await NewSession();
    if (session == null) {
        return null;
    }
    setSessionCookie(session);
    return await GetSession(session);
}

export async function AuthWrapper() {
    const user = await Auth();
    if (user == null) {
        return null;
    }

    try {
        return JSON.parse(user);
    } catch (e) {
        console.error("Invalid session payload:", e);
        clearSessionCookie();
        return null;
    }
}

async function NewSession() {
    try {
        const response = await fetch(API_ENDPOINTS.session.create);
        if (!response.ok) {
            throw new Error('Network response was not ok');
        }
        return await response.text();
    } catch (error) {
        console.error('There was a problem with the fetch operation:', error.message);
        return null;
    }
}

async function GetSession(cookieVal: string) {
    try {
        const response = await fetch(API_ENDPOINTS.session.get(cookieVal));
        if (!response.ok) {
            throw new Error('Network response was not ok');
        }
        return await response.text();
    } catch (error) {
        console.error('There was a problem with the fetch operation:', error.message);
        return null;
    }
}

export function setSessionCookie(session: string) {
    const secure = window.location.protocol === "https:" ? "; Secure" : "";
    document.cookie = `${SESSION_COOKIE}=${session}; Path=/; SameSite=Lax; Max-Age=${SESSION_MAX_AGE}${secure}`;
}

export function clearSessionCookie() {
    const secure = window.location.protocol === "https:" ? "; Secure" : "";
    document.cookie = `${SESSION_COOKIE}=; Path=/; SameSite=Lax; Max-Age=0${secure}`;
}

export function getCookiesWithValue(value: string) {
    const prefix = value + "=";
    const cookies = document.cookie.split(';');
    for (let i = 0; i < cookies.length; i++) {
        // trim() removes the leading space browsers add between cookies.
        const cookie = cookies[i].trim();
        if (cookie.indexOf(prefix) == 0) {
            // substring instead of split("=") keeps base64 padding intact.
            return cookie.substring(prefix.length);
        }
    }
    return null;
}
