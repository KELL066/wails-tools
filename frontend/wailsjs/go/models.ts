export namespace handler {
	
	export class CronResult {
	    expression: string;
	    desc: string;
	    nextRuns: string[];
	
	    static createFrom(source: any = {}) {
	        return new CronResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.expression = source["expression"];
	        this.desc = source["desc"];
	        this.nextRuns = source["nextRuns"];
	    }
	}
	export class DiffLine {
	    type: string;
	    text: string;
	    lineA?: number;
	    lineB?: number;
	
	    static createFrom(source: any = {}) {
	        return new DiffLine(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.text = source["text"];
	        this.lineA = source["lineA"];
	        this.lineB = source["lineB"];
	    }
	}
	export class JwtResult {
	    header: Record<string, any>;
	    payload: Record<string, any>;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new JwtResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.header = source["header"];
	        this.payload = source["payload"];
	        this.error = source["error"];
	    }
	}
	export class RSAKeyPair {
	    privateKey: string;
	    publicKey: string;
	
	    static createFrom(source: any = {}) {
	        return new RSAKeyPair(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.privateKey = source["privateKey"];
	        this.publicKey = source["publicKey"];
	    }
	}
	export class TextStatsResult {
	    chars: number;
	    charsNoSpace: number;
	    lines: number;
	    words: number;
	    bytes: number;
	    upper: number;
	    lower: number;
	    digits: number;
	    cn: number;
	
	    static createFrom(source: any = {}) {
	        return new TextStatsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.chars = source["chars"];
	        this.charsNoSpace = source["charsNoSpace"];
	        this.lines = source["lines"];
	        this.words = source["words"];
	        this.bytes = source["bytes"];
	        this.upper = source["upper"];
	        this.lower = source["lower"];
	        this.digits = source["digits"];
	        this.cn = source["cn"];
	    }
	}

}

