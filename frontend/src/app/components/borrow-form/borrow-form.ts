import { Component, computed, inject, input, output } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { Borrower, Equipment } from '../../models/equipment';

@Component({
  selector: 'app-borrow-form',
  imports: [ReactiveFormsModule],
  templateUrl: './borrow-form.html',
  styleUrl: './borrow-form.css',
})
export class BorrowForm {
  private readonly formBuilder = inject(FormBuilder);

  readonly equipment = input.required<Equipment[]>();
  readonly borrow = output<{ id: number; borrower: Borrower }>();

  protected readonly availableEquipment = computed(() =>
    this.equipment().filter((item) => item.available),
  );

  protected readonly form = this.formBuilder.nonNullable.group({
    equipmentId: [0, [Validators.required, Validators.min(1)]],
    firstName: ['', Validators.required],
    lastName: ['', Validators.required],
  });

  protected submit(): void {
    this.form.controls.firstName.setValue(this.form.controls.firstName.value.trim());
    this.form.controls.lastName.setValue(this.form.controls.lastName.value.trim());
    if (this.form.invalid || this.availableEquipment().length === 0) {
      this.form.markAllAsTouched();
      return;
    }

    const { equipmentId, firstName, lastName } = this.form.getRawValue();
    this.borrow.emit({
      id: Number(equipmentId),
      borrower: { firstName, lastName },
    });
    this.form.reset({ equipmentId: 0, firstName: '', lastName: '' });
  }
}
