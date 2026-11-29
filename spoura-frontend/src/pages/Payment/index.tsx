import { useEffect, useState } from "preact/hooks"
import { getCookiesWithValue } from "../../components/Auth";
import { API_ENDPOINTS } from "../../utils/api";

type ConfirmState = "idle" | "confirming" | "done" | "error";

export function Payment () {
    // Read the query string once. Stripe's redirect is client controlled, so
    // the backend verifies the PaymentIntent before any order is recorded.
    const [params] = useState(() => {
        const search = new URLSearchParams(window.location.search);
        return {
            redirectStatus: search.get("redirect_status"),
            paymentIntent: search.get("payment_intent"),
        };
    });
    const [state, setState] = useState<ConfirmState>("idle");

    useEffect(() => {
        if (params.redirectStatus !== "succeeded") {
            return;
        }

        const paymentIntent = params.paymentIntent;
        if (!paymentIntent) {
            setState("error");
            return;
        }

        // Guard against re-running confirmation when the page is refreshed or
        // the component re-mounts with the same intent.
        const guardKey = `spoura_paid_${paymentIntent}`;
        if (sessionStorage.getItem(guardKey) === "done") {
            setState("done");
            return;
        }

        let cancelled = false;
        const clearCart = async () => {
            setState("confirming");
            try {
                const session = getCookiesWithValue("spoura_session");
                if (!session) {
                    throw new Error("Missing session");
                }
                const url = `${API_ENDPOINTS.clearCart(session)}?payment_intent=${encodeURIComponent(paymentIntent)}`;
                const response = await fetch(url);
                if (!response.ok) {
                    const body = await response.text();
                    if (response.status === 409) {
                        // The order was already recorded for this intent (for
                        // example after a refresh in a new tab). Treat it as
                        // success rather than reporting a false failure.
                        sessionStorage.setItem(guardKey, "done");
                        if (!cancelled) {
                            window.history.replaceState({}, "", "/payment");
                            setState("done");
                        }
                        return;
                    }
                    throw new Error(body);
                }
                sessionStorage.setItem(guardKey, "done");
                if (!cancelled) {
                    // Drop the intent from the URL so a refresh cannot replay it.
                    window.history.replaceState({}, "", "/payment");
                    setState("done");
                }
            } catch (error) {
                console.error("Unable to confirm payment:", error.message);
                if (!cancelled) {
                    setState("error");
                }
            }
        };

        clearCart();
        return () => { cancelled = true; };
    }, [params]);

    if (state === "done") {
        return (
            <div class="text-center mt-20">
                <h1 class="text-center font-extrabold text-transparent text-3xl bg-clip-text bg-gradient-to-r from-blue-500 to-blue-900">Payment Success</h1>
                <p>Thank you for your purchase!</p>
                <a href="/" class="text-black underline mt-2">Go back to homepage</a>
            </div>
        )
    }

    if (state === "error") {
        return (
            <div class="text-center mt-20">
                <h1 class="text-center font-extrabold text-transparent text-3xl bg-clip-text bg-gradient-to-r from-blue-500 to-blue-900">Payment Not Confirmed</h1>
                <p>We could not verify this payment, so no order has been recorded.</p>
                <a href="/cart" class="text-black underline mt-2">Back to cart</a>
            </div>
        )
    }

    if (params.redirectStatus === "succeeded" || state === "confirming") {
        return (
            <div class="text-center mt-20">
                <h1 class="text-center font-extrabold text-transparent text-3xl bg-clip-text bg-gradient-to-r from-blue-500 to-blue-900">Confirming Payment</h1>
                <p>Please wait while we confirm your payment...</p>
            </div>
        )
    }

    if (params.redirectStatus) {
        return (
            <div class="text-center mt-20">
                <h1 class="text-center font-extrabold text-transparent text-3xl bg-clip-text bg-gradient-to-r from-blue-500 to-blue-900">Payment Failed</h1>
                <p>Your payment failed. Please try again.</p>
                <a href="/cart" class="text-black underline mt-2">Back to cart</a>
            </div>
        )
    }

    return (
        <div class="text-center mt-20">
            <h1 class="text-center font-extrabold text-transparent text-3xl bg-clip-text bg-gradient-to-r from-blue-500 to-blue-900">Payment Processing</h1>
            <p>You have no ongoing payment.</p>
            <a href="/" class="text-black underline mt-2">Go back to homepage</a>
        </div>
    )
}
