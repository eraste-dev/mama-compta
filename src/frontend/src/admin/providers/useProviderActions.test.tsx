// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { ProviderRow } from "../../types/admin";
import { provider, resetAdminTests, stubServer } from "../shared/testSupport";
import { useProviderActions } from "./useProviderActions";

const wrapper = ({ children }: { children: ReactNode }) => (
  <QueryClientProvider client={new QueryClient()}>{children}</QueryClientProvider>
);
const row = { role: "llm", ...provider("local") } as unknown as ProviderRow;

afterEach(() => {
  cleanup();
  resetAdminTests();
});

describe("useProviderActions", () => {
  it("annonce un test réussi avec le temps de réponse (FR-030)", async () => {
    stubServer({ "POST /providers/test": () => Response.json({ ok: true, latencyMs: 7, detail: "ok" }) });
    const { result } = renderHook(() => useProviderActions(vi.fn()), { wrapper });
    act(() => result.current.test.mutate(row));
    await waitFor(() => expect(result.current.notice?.severity).toBe("success"));
    expect(result.current.notice?.text).toContain("local");
    expect(result.current.notice?.text).toContain("7 ms");
  });

  it("prévient l'écran parent quand la session est perdue", async () => {
    stubServer({ "POST /providers/test": () => Response.json({ error: "x" }, { status: 401 }) });
    const onSessionLost = vi.fn();
    const { result } = renderHook(() => useProviderActions(onSessionLost), { wrapper });
    act(() => result.current.test.mutate(row));
    await waitFor(() => expect(onSessionLost).toHaveBeenCalledOnce());
    expect(result.current.notice?.severity).toBe("error");
  });

  it("efface le message avec dismiss", async () => {
    stubServer({ "POST /providers/test": () => Response.json({ ok: false, latencyMs: 1, detail: "unreachable" }) });
    const { result } = renderHook(() => useProviderActions(vi.fn()), { wrapper });
    act(() => result.current.test.mutate(row));
    await waitFor(() => expect(result.current.notice).not.toBeNull());
    act(() => result.current.dismiss());
    expect(result.current.notice).toBeNull();
  });
});
