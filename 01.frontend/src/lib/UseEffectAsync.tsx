import { DependencyList, useEffect } from "react";

export const UseEffectAsync = (callback: () => Promise<any>, deps?: DependencyList) => {
    useEffect(()=>{
        (async ()=> {
            await callback();
        })();
    }, deps)
};