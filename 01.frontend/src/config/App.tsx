import { App, RouteType } from "../lib/App";
import { RouteList } from "./RouteList";

App({
    routeType: RouteType.Hash,
    routings: RouteList,
});

