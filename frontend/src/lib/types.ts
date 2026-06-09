export interface User {
	id: string;
	email: string;
	name: string;
	createdAt: string;
}

export interface Account {
	id: string;
	userId: string;
	provider: 'google' | 'outlook' | 'zoho' | 'smtp';
	email: string;
	displayName: string;
	imapHost?: string;
	imapPort?: number;
	imapTls: boolean;
	smtpHost?: string;
	smtpPort?: number;
	smtpTls: boolean;
	isActive: boolean;
	lastSyncedAt?: string;
	createdAt: string;
}

export interface Address {
	name: string;
	address: string;
}

export interface Attachment {
	filename: string;
	size: number;
	mimeType: string;
	url?: string;
}

export interface Email {
	id: string;
	accountId: string;
	uid: number;
	messageId: string;
	folder: string;
	fromName: string;
	fromAddress: string;
	toAddresses: Address[];
	ccAddresses: Address[];
	bccAddresses: Address[];
	subject: string;
	preview: string;
	bodyText: string;
	bodyHtml: string;
	isRead: boolean;
	isStarred: boolean;
	isDeleted: boolean;
	labels: string[];
	attachments: Attachment[];
	sentAt?: string;
	createdAt: string;
}

export interface EmailListResponse {
	emails: Email[];
	total: number;
	page: number;
	pages: number;
}

export interface SendEmailPayload {
	accountId: string;
	to: Address[];
	cc?: Address[];
	bcc?: Address[];
	subject: string;
	bodyText?: string;
	bodyHtml?: string;
	inReplyTo?: string;
}

export interface WSMessage {
	type: 'new_email' | 'email_updated' | 'sync_complete';
	payload: unknown;
}

export type Folder = {
	name: string;
	label: string;
	icon: string;
	unread?: number;
};
