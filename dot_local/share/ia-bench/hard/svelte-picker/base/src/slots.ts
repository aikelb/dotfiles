export type Slot = { id: string; day: number; time: string; taken: number; capacity: number };

export const DAYS = ["Lunes", "Martes", "Miércoles", "Jueves", "Viernes", "Sábado", "Domingo"] as const;

export const free = (slot: Slot) => Math.max(slot.capacity - slot.taken, 0);
