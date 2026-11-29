const runtimeURL = "/wails/runtime.js";

export async function invoke<T>(method: string, ...args: (string | number)[]): Promise<T> {
  const { Call } = await import(/* @vite-ignore */ runtimeURL);
  return Call.ByName(method, ...args);
}
