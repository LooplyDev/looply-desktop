export namespace lyrics {
	
	export class Word {
	    time: number;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new Word(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.text = source["text"];
	    }
	}
	export class Line {
	    time: number;
	    text: string;
	    end?: number;
	    words?: Word[];
	
	    static createFrom(source: any = {}) {
	        return new Line(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.text = source["text"];
	        this.end = source["end"];
	        this.words = this.convertValues(source["words"], Word);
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
	export class Result {
	    found: boolean;
	    synced: boolean;
	    instrumental: boolean;
	    lines: Line[];
	    plain?: string;
	    trackName?: string;
	    artistName?: string;
	    source?: string;
	    sourceUrl?: string;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.found = source["found"];
	        this.synced = source["synced"];
	        this.instrumental = source["instrumental"];
	        this.lines = this.convertValues(source["lines"], Line);
	        this.plain = source["plain"];
	        this.trackName = source["trackName"];
	        this.artistName = source["artistName"];
	        this.source = source["source"];
	        this.sourceUrl = source["sourceUrl"];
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

}

export namespace main {
	
	export class SpotifyImportResult {
	    title: string;
	    tracks: ytm.Item[];
	    total: number;
	    skipped: number;
	
	    static createFrom(source: any = {}) {
	        return new SpotifyImportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.tracks = this.convertValues(source["tracks"], ytm.Item);
	        this.total = source["total"];
	        this.skipped = source["skipped"];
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
	export class UpdateStatus {
	    state: string;
	    current: string;
	    latest: string;
	    progress: number;
	    message: string;
	    releaseUrl: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.current = source["current"];
	        this.latest = source["latest"];
	        this.progress = source["progress"];
	        this.message = source["message"];
	        this.releaseUrl = source["releaseUrl"];
	    }
	}

}

export namespace offline {
	
	export class Entry {
	    id: string;
	    item: ytm.Item;
	    quality: number;
	    size: number;
	    ext: string;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new Entry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.item = this.convertValues(source["item"], ytm.Item);
	        this.quality = source["quality"];
	        this.size = source["size"];
	        this.ext = source["ext"];
	        this.updatedAt = source["updatedAt"];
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

}

export namespace store {
	
	export class CustomPlaylist {
	    id: string;
	    title: string;
	    tracks: ytm.Item[];
	
	    static createFrom(source: any = {}) {
	        return new CustomPlaylist(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.tracks = this.convertValues(source["tracks"], ytm.Item);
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
	export class Settings {
	    onboarded: boolean;
	    termsAccepted: boolean;
	    termsVersion: string;
	    termsAcceptedAt: string;
	    theme: string;
	    accent: string;
	    lang: string;
	    snow: boolean;
	    volume: number;
	    audioKbps: number;
	    downloadKbps: number;
	    liked: ytm.Item[];
	    recent: ytm.Item[];
	    playlists: ytm.Item[];
	    customPlaylists: CustomPlaylist[];
	    newYearEnabled?: boolean;
	    newYearSong?: ytm.Item;
	    newYearOffset?: number;
	    newYearNotice?: string;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.onboarded = source["onboarded"];
	        this.termsAccepted = source["termsAccepted"];
	        this.termsVersion = source["termsVersion"];
	        this.termsAcceptedAt = source["termsAcceptedAt"];
	        this.theme = source["theme"];
	        this.accent = source["accent"];
	        this.lang = source["lang"];
	        this.snow = source["snow"];
	        this.volume = source["volume"];
	        this.audioKbps = source["audioKbps"];
	        this.downloadKbps = source["downloadKbps"];
	        this.liked = this.convertValues(source["liked"], ytm.Item);
	        this.recent = this.convertValues(source["recent"], ytm.Item);
	        this.playlists = this.convertValues(source["playlists"], ytm.Item);
	        this.customPlaylists = this.convertValues(source["customPlaylists"], CustomPlaylist);
	        this.newYearEnabled = source["newYearEnabled"];
	        this.newYearSong = this.convertValues(source["newYearSong"], ytm.Item);
	        this.newYearOffset = source["newYearOffset"];
	        this.newYearNotice = source["newYearNotice"];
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

}

export namespace ytm {
	
	export class Item {
	    kind: string;
	    id: string;
	    title: string;
	    subtitle: string;
	    artist?: string;
	    album?: string;
	    duration?: string;
	    thumb: string;
	    plays?: string;
	    meta?: string;
	    author?: string;
	    explicit?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Item(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.id = source["id"];
	        this.title = source["title"];
	        this.subtitle = source["subtitle"];
	        this.artist = source["artist"];
	        this.album = source["album"];
	        this.duration = source["duration"];
	        this.thumb = source["thumb"];
	        this.plays = source["plays"];
	        this.meta = source["meta"];
	        this.author = source["author"];
	        this.explicit = source["explicit"];
	    }
	}
	export class ArtistResult {
	    id: string;
	    name: string;
	    subtitle: string;
	    thumb: string;
	    tracks: Item[];
	    albums: Item[];
	    singles: Item[];
	
	    static createFrom(source: any = {}) {
	        return new ArtistResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.subtitle = source["subtitle"];
	        this.thumb = source["thumb"];
	        this.tracks = this.convertValues(source["tracks"], Item);
	        this.albums = this.convertValues(source["albums"], Item);
	        this.singles = this.convertValues(source["singles"], Item);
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
	export class Collection {
	    kind: string;
	    id: string;
	    title: string;
	    subtitle: string;
	    description: string;
	    meta: string;
	    thumb: string;
	    tracks: Item[];
	
	    static createFrom(source: any = {}) {
	        return new Collection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.id = source["id"];
	        this.title = source["title"];
	        this.subtitle = source["subtitle"];
	        this.description = source["description"];
	        this.meta = source["meta"];
	        this.thumb = source["thumb"];
	        this.tracks = this.convertValues(source["tracks"], Item);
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
	export class Section {
	    title: string;
	    items: Item[];
	
	    static createFrom(source: any = {}) {
	        return new Section(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.items = this.convertValues(source["items"], Item);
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
	export class HomeResult {
	    sections: Section[];
	
	    static createFrom(source: any = {}) {
	        return new HomeResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sections = this.convertValues(source["sections"], Section);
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
	

}

