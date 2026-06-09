import type {
  BaseHook,
  EvaluationDetails,
  FlagValue,
  HookContext,
} from "@openfeature/core";

export class LoggingHook implements BaseHook {
  before(hookContext: Readonly<HookContext<FlagValue>>) {
    console.log(
      `[OpenFeature] before evaluation — flag: "${hookContext.flagKey}", type: ${hookContext.flagValueType}, default: ${hookContext.defaultValue}`,
    );
  }

  after(
    hookContext: Readonly<HookContext<FlagValue>>,
    evaluationDetails: EvaluationDetails<FlagValue>,
  ) {
    console.log(
      `[OpenFeature] after evaluation — flag: "${hookContext.flagKey}", value: ${evaluationDetails.value}, variant: ${evaluationDetails.variant ?? "n/a"}, reason: ${evaluationDetails.reason ?? "n/a"}`,
    );
  }
}
