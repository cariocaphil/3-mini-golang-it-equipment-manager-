import { Injectable, signal } from '@angular/core';
import { Borrower, Equipment } from '../models/equipment';

const SAMPLE_EQUIPMENT: Equipment[] = [
  {
    id: 1,
    name: 'Dell Latitude 7450',
    category: 'Ordinateur portable',
    available: true,
    borrowerFirstName: null,
    borrowerLastName: null,
    borrowedAt: null,
    lastReturnedAt: '2026-11-18',
  },
  {
    id: 2,
    name: 'LG UltraFine 27"',
    category: 'Écran',
    available: true,
    borrowerFirstName: null,
    borrowerLastName: null,
    borrowedAt: null,
    lastReturnedAt: null,
  },
  {
    id: 3,
    name: 'Logitech MX Keys',
    category: 'Clavier',
    available: true,
    borrowerFirstName: null,
    borrowerLastName: null,
    borrowedAt: null,
    lastReturnedAt: '2026-12-02',
  },
  {
    id: 4,
    name: 'Jabra Evolve2 65',
    category: 'Casque',
    available: true,
    borrowerFirstName: null,
    borrowerLastName: null,
    borrowedAt: null,
    lastReturnedAt: null,
  },
];

function today(): string {
  return new Date().toISOString().slice(0, 10);
}

/**
 * Local inventory used by the starter UI.
 *
 * TODO: replace this mock with an HTTP client that calls the Go API in PR #4.
 */
@Injectable({ providedIn: 'root' })
export class EquipmentMockService {
  private readonly equipmentSignal = signal<Equipment[]>(
    SAMPLE_EQUIPMENT.map((item) => ({ ...item })),
  );

  readonly equipment = this.equipmentSignal.asReadonly();

  reset(): void {
    this.equipmentSignal.set(SAMPLE_EQUIPMENT.map((item) => ({ ...item })));
  }

  borrow(id: number, borrower: Borrower): void {
    this.equipmentSignal.update((items) =>
      items.map((item) => {
        if (item.id !== id || !item.available) {
          return item;
        }
        return {
          ...item,
          available: false,
          borrowerFirstName: borrower.firstName,
          borrowerLastName: borrower.lastName,
          borrowedAt: today(),
        };
      }),
    );
  }

  returnEquipment(id: number): void {
    this.equipmentSignal.update((items) =>
      items.map((item) => {
        if (item.id !== id || item.available) {
          return item;
        }
        return {
          ...item,
          available: true,
          borrowerFirstName: null,
          borrowerLastName: null,
          borrowedAt: null,
          lastReturnedAt: today(),
        };
      }),
    );
  }
}
