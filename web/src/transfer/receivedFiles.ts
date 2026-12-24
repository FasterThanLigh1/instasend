export interface ReceivedFile {
  id: number;
  name: string;
  size: number;
  url: string;
}

/**
 * Complete files waiting to be saved. It outlives a connection,
 * so files stay available after the other device leaves.
 */
export class ReceivedFiles {
  private files: ReceivedFile[] = [];
  private lastId = 0;

  constructor(private readonly onChange: (files: ReceivedFile[]) => void) {}

  get totalBytes(): number {
    return this.files.reduce((total, file) => total + file.size, 0);
  }

  add(name: string, contents: Blob): void {
    this.lastId += 1;
    const url = URL.createObjectURL(contents);
    this.files = [...this.files, { id: this.lastId, name, size: contents.size, url }];
    this.onChange(this.files);
  }

  remove(id: number): void {
    const removed = this.files.find((file) => file.id === id);
    if (!removed) return;
    URL.revokeObjectURL(removed.url);
    this.files = this.files.filter((file) => file.id !== id);
    this.onChange(this.files);
  }
}
