"use client";

import {
  EvaluationContext,
  OpenFeatureProvider as OFProvider,
  OpenFeature,
} from "@openfeature/react-sdk";
import { useEffect, useRef } from "react";
import { useSize } from "@/hooks/use-size";
import { GoFeatureFlagWebProvider } from "@openfeature/go-feature-flag-web-provider";
import DevCycleProvider from "@devcycle/openfeature-web-provider";

export function OpenFeatureProvider({
  context,
  children,
}: {
  context: EvaluationContext;
  children: React.ReactNode;
}) {
  const hasInitialized = useRef(false);
  const size = useSize();

  useEffect(() => {
    if (hasInitialized.current) {
      OpenFeature.setContext({ ...OpenFeature.getContext(), size });
    }
  }, [size]);

  useEffect(() => {
    if (!hasInitialized.current) {
      // OpenFeature.addHooks(new LoggingHook());
      OpenFeature.setProviderAndWait(
        // initializeGoFeatureFlagProvider(),
        initializeDevCycleProvider(),
        // set the context (with the screen size)
        { ...context, size },
      );
      hasInitialized.current = true;
    }
    return () => {
      OpenFeature.close();
    };
  });

  return <OFProvider>{children}</OFProvider>;
}

// initialize the GoFeatureFlag provider
// eslint-disable-next-line @typescript-eslint/no-unused-vars
function initializeGoFeatureFlagProvider() {
  return new GoFeatureFlagWebProvider({
    endpoint: "http://localhost:1031",
    disableDataCollection: true,
  });
}

// initialize the DevCycle provider
// eslint-disable-next-line @typescript-eslint/no-unused-vars
function initializeDevCycleProvider() {
  return new DevCycleProvider(
    process.env.NEXT_PUBLIC_DEVCYCLE_CLIENT_SDK_KEY ?? "",
    {
      disableRealtimeUpdates: true,
      disableAutomaticEventLogging: true,
      disableCustomEventLogging: true,
    },
  );
}
