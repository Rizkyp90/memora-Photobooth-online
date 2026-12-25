export type PublicSettings = {
	appName: string;
	tagline: string;
	photoRetentionHours: number;
	shareRetentionDays: number;
	roomExpirationMinutes: number;
	maxRoomCapacity: number;
	maxUploadBytes: number;
	maintenanceMode: boolean;
};

export type Category = { id: number; kind: string; slug: string; name: string };

export type Overview = {
	activeSessions: number;
	activeRooms: number;
	totalAssets: number;
	publishedTemplates: number;
	userStorageBytes: number;
	assetStorageBytes: number;
};

export type AdminIdentity = { username: string; csrfToken: string; expiresAt: string };

export type CategoryKind = 'template' | 'backdrop' | 'sticker' | 'font' | 'frame';
export type CategoryFull = Category & { sortOrder: number; isActive: boolean };

export type Backdrop = {
	id: number; categoryId: number | null; categoryName: string | null; title: string; description: string;
	isActive: boolean; imageUrl: string; thumbnailUrl: string; createdAt: string;
};
export type Sticker = {
	id: number; categoryId: number | null; categoryName: string | null; title: string; tags: string[];
	isActive: boolean; imageUrl: string;
};
export type Font = { id: number; family: string; category: string; isActive: boolean; fileUrl: string };
export type FilterPreset = {
	id: number; slug: string; title: string; params: Record<string, unknown>;
	defaultIntensity: number; sortOrder: number; isActive: boolean;
};
export type FrameSlot = { x: number; y: number; width: number; height: number; rotation: number; aspectRatio: string };
export type Frame = {
	id: number; slug: string; title: string; canvasWidth: number; canvasHeight: number; borderWidth: number;
	slotSpacing: number; backgroundColor: string; isActive: boolean; slots: FrameSlot[];
};
export type TemplateElement = { stickerId: number; stickerUrl: string; props: { x?: number; y?: number; size?: number }; zIndex: number };
export type Template = {
	id: number; slug: string; title: string; categoryId: number | null; categoryName: string | null;
	frameId: number | null; backdropId: number | null; defaultFontId: number | null; mode: 'strip' | 'polaroid' | 'custom';
	isPublished: boolean; usesCount: number; backdropUrl: string; frame: Frame | null; elements: TemplateElement[];
};

export type Photo = { id: string; slot: number; width: number; height: number; previewUrl: string; originalUrl: string; createdAt: string };
export type PhotoSession = {
	id: string; kind: string; title: string; mode: string; photoCount: number; countdownSeconds: number; templateSlug: string | null;
	backdropId: number | null; status: string; createdAt: string; expiresAt: string; photos: Photo[];
	roomCode: string | null; perPerson: number | null;
};

export type GalleryItem = {
	id: string; kind: 'solo' | 'group'; mode: 'strip' | 'polaroid' | 'custom'; title: string; createdAt: string; expiresAt: string;
	photoCount: number; finished: boolean; shared: boolean; previewUrl: string;
};
export type GuestbookEntry = { id: string; author: string; message: string; createdAt: string; reactions: Record<string, number> };
export type ModerationEntry = GuestbookEntry & { hidden: boolean; reports: number };
export type AdminGuestbookEntry = ModerationEntry & { shareId: string; blocked: boolean; live: boolean };
export type GuestbookView = {
	title: string; caption: string; previewUrl: string; expiresAt: string; isOwner: boolean; readable: boolean; public: boolean;
	allowAnonymous: boolean; acceptingMessages: boolean; entries: GuestbookEntry[];
};
export type GuestbookSettings = { enabled: boolean; public: boolean; allowAnonymous: boolean; acceptingMessages: boolean; blocked: boolean };
