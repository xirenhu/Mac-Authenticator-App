export namespace app {
	
	export class Account {
	    label: string;
	    code: string;
	    ttl: number;
	
	    static createFrom(source: any = {}) {
	        return new Account(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.code = source["code"];
	        this.ttl = source["ttl"];
	    }
	}

}

