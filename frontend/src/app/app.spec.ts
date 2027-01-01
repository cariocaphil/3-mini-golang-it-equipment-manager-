import { TestBed } from '@angular/core/testing';
import { App } from './app';
import { EquipmentMockService } from './services/equipment.mock.service';

describe('App', () => {
  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [App],
    }).compileComponents();
    TestBed.inject(EquipmentMockService).reset();
  });

  it('should create the app', () => {
    const fixture = TestBed.createComponent(App);
    expect(fixture.componentInstance).toBeTruthy();
  });

  it('should render the mock equipment inventory', async () => {
    const fixture = TestBed.createComponent(App);
    await fixture.whenStable();
    const compiled = fixture.nativeElement as HTMLElement;

    expect(compiled.querySelector('h1')?.textContent).toContain('EquipIT');
    expect(compiled.textContent).toContain('Dell Latitude 7450');
    expect(compiled.textContent).toContain('Ordinateur portable');
    expect(compiled.textContent).toContain('Disponible');
  });

  it('should borrow equipment in local mock state', async () => {
    const fixture = TestBed.createComponent(App);
    await fixture.whenStable();
    borrowFirstItem(fixture.nativeElement as HTMLElement);
    fixture.detectChanges();
    await fixture.whenStable();

    const compiled = fixture.nativeElement as HTMLElement;
    const row = inventoryRow(compiled, 'Dell Latitude 7450');
    expect(row?.textContent).toContain('Emprunté');
    expect(row?.textContent).toContain('Ada Lovelace');
    expect(row?.textContent).toContain('Retourner');
  });

  it('should return equipment in local mock state', async () => {
    const fixture = TestBed.createComponent(App);
    await fixture.whenStable();
    borrowFirstItem(fixture.nativeElement as HTMLElement);
    fixture.detectChanges();
    await fixture.whenStable();

    const compiled = fixture.nativeElement as HTMLElement;
    const returnButton = Array.from(compiled.querySelectorAll('button')).find(
      (button) => button.textContent?.trim() === 'Retourner',
    );
    expect(returnButton).toBeTruthy();
    returnButton?.click();
    fixture.detectChanges();
    await fixture.whenStable();

    const row = inventoryRow(compiled, 'Dell Latitude 7450');
    expect(row?.textContent).toContain('Disponible');
    expect(row?.textContent).not.toContain('Ada Lovelace');
  });
});

function borrowFirstItem(compiled: HTMLElement): void {
  const select = compiled.querySelector('select') as HTMLSelectElement;
  const option = Array.from(select.options).find((item) =>
    item.textContent?.includes('Dell Latitude 7450'),
  );
  if (!option) {
    throw new Error('Dell Latitude 7450 option was not found');
  }

  select.value = option.value;
  select.dispatchEvent(new Event('input'));
  select.dispatchEvent(new Event('change'));

  setInputValue(compiled, 'firstName', 'Ada');
  setInputValue(compiled, 'lastName', 'Lovelace');

  const form = compiled.querySelector('form') as HTMLFormElement;
  form.requestSubmit();
}

function setInputValue(compiled: HTMLElement, controlName: string, value: string): void {
  const input = compiled.querySelector(
    `input[formcontrolname="${controlName}"]`,
  ) as HTMLInputElement;
  input.value = value;
  input.dispatchEvent(new Event('input'));
}

function inventoryRow(compiled: HTMLElement, name: string): HTMLTableRowElement | undefined {
  return Array.from(compiled.querySelectorAll('tbody tr')).find((row) =>
    row.textContent?.includes(name),
  ) as HTMLTableRowElement | undefined;
}
