import { Component, inject } from '@angular/core';
import { BorrowForm } from './components/borrow-form/borrow-form';
import { EquipmentTable } from './components/equipment-table/equipment-table';
import { Borrower } from './models/equipment';
import { EquipmentMockService } from './services/equipment.mock.service';

@Component({
  selector: 'app-root',
  imports: [BorrowForm, EquipmentTable],
  templateUrl: './app.html',
  styleUrl: './app.css',
})
export class App {
  private readonly equipmentService = inject(EquipmentMockService);

  protected readonly equipment = this.equipmentService.equipment;

  protected borrow(event: { id: number; borrower: Borrower }): void {
    this.equipmentService.borrow(event.id, event.borrower);
  }

  protected returnItem(id: number): void {
    this.equipmentService.returnEquipment(id);
  }
}
