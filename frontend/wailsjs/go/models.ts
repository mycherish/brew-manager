export namespace main {
	
	export class ActionResponse {
	    success: boolean;
	    message: string;
	    data?: any;
	
	    static createFrom(source: any = {}) {
	        return new ActionResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.message = source["message"];
	        this.data = source["data"];
	    }
	}
	export class BrewTap {
	    name: string;
	    url: string;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new BrewTap(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.url = source["url"];
	        this.description = source["description"];
	    }
	}
	export class BrewPackage {
	    name: string;
	    version: string;
	    status: string;
	    abnormal: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BrewPackage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.version = source["version"];
	        this.status = source["status"];
	        this.abnormal = source["abnormal"];
	    }
	}
	export class BrewData {
	    formulae: BrewPackage[];
	    casks: BrewPackage[];
	    taps: BrewTap[];
	
	    static createFrom(source: any = {}) {
	        return new BrewData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.formulae = this.convertValues(source["formulae"], BrewPackage);
	        this.casks = this.convertValues(source["casks"], BrewPackage);
	        this.taps = this.convertValues(source["taps"], BrewTap);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class LaunchGroup {
	    name: string;
	    brew_services: string[];
	    docker_containers: string[];
	
	    static createFrom(source: any = {}) {
	        return new LaunchGroup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.brew_services = source["brew_services"];
	        this.docker_containers = source["docker_containers"];
	    }
	}

}

