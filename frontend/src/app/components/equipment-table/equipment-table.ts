import { Component, input, output } from '@angular/core';
import { Equipment } from '../../models/equipment';
import { borrowerName, formatDate } from '../../format';

@Component({
  selector: 'app-equipment-table',
  templateUrl: './equipment-table.html',
  styleUrl: './equipment-table.css',
})
export class EquipmentTable {
  readonly equipment = input.required<Equipment[]>();
  readonly returnItem = output<number>();

  protected readonly formatDate = formatDate;
  protected readonly borrowerName = borrowerName;
}
