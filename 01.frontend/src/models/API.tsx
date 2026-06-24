import { Auth } from "./Auth";

const endpointUrl = "./__api";

// @ts-ignore
interface APIInit extends RequestInit {
    headers?: {[name: string]: string | number} | undefined,
    body?: BodyInit | null | undefined | {[name: string]: Array<string> | Array<number> | Array<any> | string | number | boolean | null | undefined},
    query?: {[key: string] : string | number | boolean | null | undefined},
}

/**
 * API呼び出し
 * @param url 
 * @param options 
 * @returns 
 */
export const API = async (url: string, options?: APIInit) => {
    try {
        if (!options) options = {} as APIInit;
        if (options?.body) options.body = JSON.stringify(options.body);
        // @ts-ignore
        if (!options?.headers) options.headers = {};
        if (options.query) {
            // @ts-ignore
            const query = new URLSearchParams(options.query);
            url += "?" + query.toString();
        }
        // @ts-ignore
        options.headers["Content-Type"] = "application/json";

        const res0 = await fetch(endpointUrl + url, options as RequestInit);
        const res = await res0.json();
        return res;
    } catch(error) {
        console.error(error);
        return error;
    }
};

/**
 * 認証API呼び出し
 * @param url 
 * @param options 
 * @returns 
 */
export const AuthenticatedAPI = async (url: string, options?: APIInit) => {
    if (!options) options = {} as APIInit;
    if (!options.headers) options.headers = {};
    if (options.query) {
        // @ts-ignore
        const query = new URLSearchParams(options.query);
        url += "?" + query.toString();
    }

    const auth = Auth.get();

    options.headers = {
        UUID: auth.uuid,
        Authorization: await sha256(auth.tokenSalt + new Date().getTime()),
    };

    return await API(url, options);
};

const sha256 = async (text: string) => {
  const encoder = new TextEncoder();
  const data = encoder.encode(text);
  const hashBuffer = await crypto.subtle.digest('SHA-256', data);

  // ArrayBuffer → hex文字列に変換
  const hashArray = Array.from(new Uint8Array(hashBuffer));
  const hashHex = hashArray.map(b => b.toString(16).padStart(2, '0')).join('');

  return hashHex;
};