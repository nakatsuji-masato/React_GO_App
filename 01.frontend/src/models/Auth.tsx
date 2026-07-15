import { API } from "./API";
import { Method } from "./Enum";

const SYMBOLNAME = "SAVATORA";

interface AuthClient {
    accountId: string,
    uuid: string,
    tokenSalt: string,
    user: string,
    email: string,
}

export const Auth = {

    makeUUID: ()=>{
        const lbn = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz";
        let str = "";
        for(let n = 0 ; n < 64 ; n++) {
            const index = Math.round(Math.random() * 1000000);
            const word = lbn[index % lbn.length];
            str += word;
        }
        return str;
    },

    getUUID: ()=>{
        const data = Auth.get();
        if (!data.uuid) {
            data.uuid =  Auth.makeUUID();
            Auth.set(data);
            return data.uuid;
        }
        return data.uuid;
    },

    get: () : AuthClient =>{
        const data = sessionStorage.getItem(SYMBOLNAME);
        if (!data) return {} as AuthClient;
        return JSON.parse(data);
    },

    set: (data: AuthClient) => {
        sessionStorage.setItem(SYMBOLNAME, JSON.stringify(data));
    },

    /**
     * ログイン
     * @param username 
     * @param password 
     * @returns 
     */
    login: async (username: string, password: string) => {

        const uuid = Auth.getUUID();

        const res = await API("/user/login", {
            method: Method.POST,
            body: {
                username,
                password,
                uuid,
            },
        });

        if (!res.status) return res;

        const authData = Auth.get();
        authData.accountId = res.userData.identify;
        authData.tokenSalt = res.userData.tokenSalt;
        authData.user = res.userData.user;
        authData.email = res.userData.email;
        Auth.set(authData);

        return res;
    },

    /**
     * ログイン確認 
     */
    loginCheck: ()=>{
        return (Auth.get().tokenSalt !== undefined);
    },

    /**
     * ログアウト
     */
    logout: async () => {
        const authData = Auth.get();

        const body = {
            accountId: authData.accountId,
        };

        await API("/user/logout", {
            method: Method.POST,
            body,
        });

        const newData = {} as AuthClient;
        newData.uuid = authData.uuid;
        Auth.set(newData);
    },
};