export namespace main {
	
	export class AppInfo {
	    api_base_url: string;
	    data_dir: string;
	    db_path: string;
	    images_dir: string;
	
	    static createFrom(source: any = {}) {
	        return new AppInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.api_base_url = source["api_base_url"];
	        this.data_dir = source["data_dir"];
	        this.db_path = source["db_path"];
	        this.images_dir = source["images_dir"];
	    }
	}

}

