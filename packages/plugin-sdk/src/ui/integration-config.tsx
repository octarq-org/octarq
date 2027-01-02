import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  type ReactNode,
} from "react";

export interface IntegrationConfigOptions {
  category: string;
  provider?: string;
  itemId?: number;
  mode?: "create" | "edit" | "edit-or-create";
  title?: string;
}

export interface IntegrationConfigResult {
  saved: boolean;
  itemId?: number;
  provider?: string;
  name?: string;
}

export type IntegrationConfigFn = (
  opts: IntegrationConfigOptions,
) => Promise<IntegrationConfigResult>;

const IntegrationConfigContext = createContext<IntegrationConfigFn | null>(null);

const NOOP: IntegrationConfigFn = () => Promise.resolve({ saved: false });

let dispatch: IntegrationConfigFn | null = null;

export const openIntegrationConfig: IntegrationConfigFn = (opts) =>
  (dispatch ?? NOOP)(opts);

export function IntegrationConfigProvider({
  children,
  handler,
}: {
  children: ReactNode;
  handler: IntegrationConfigFn;
}) {
  const handlerRef = useRef(handler);
  handlerRef.current = handler;

  const invoke = useCallback<IntegrationConfigFn>(
    (opts) => handlerRef.current(opts),
    [],
  );

  useEffect(() => {
    dispatch = invoke;
    return () => {
      if (dispatch === invoke) dispatch = null;
    };
  }, [invoke]);

  const value = useMemo(() => invoke, [invoke]);

  return (
    <IntegrationConfigContext.Provider value={value}>
      {children}
    </IntegrationConfigContext.Provider>
  );
}

export function useIntegrationConfig(): IntegrationConfigFn {
  return useContext(IntegrationConfigContext) ?? NOOP;
}
