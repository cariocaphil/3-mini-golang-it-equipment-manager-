import { TestBed } from '@angular/core/testing';
import { EquipmentMockService } from './equipment.mock.service';

describe('EquipmentMockService', () => {
  let service: EquipmentMockService;

  beforeEach(() => {
    TestBed.configureTestingModule({});
    service = TestBed.inject(EquipmentMockService);
    service.reset();
  });

  it('exposes the hardcoded sample inventory', () => {
    expect(service.equipment().length).toBe(4);
    expect(service.equipment()[0].name).toBe('Dell Latitude 7450');
  });

  it('borrows equipment in local state', () => {
    service.borrow(1, { firstName: 'Ada', lastName: 'Lovelace' });

    const item = service.equipment().find((entry) => entry.id === 1);
    expect(item?.available).toBe(false);
    expect(item?.borrowerFirstName).toBe('Ada');
    expect(item?.borrowerLastName).toBe('Lovelace');
    expect(item?.borrowedAt).toBeTruthy();
  });

  it('returns equipment in local state', () => {
    service.borrow(1, { firstName: 'Ada', lastName: 'Lovelace' });
    service.returnEquipment(1);

    const item = service.equipment().find((entry) => entry.id === 1);
    expect(item?.available).toBe(true);
    expect(item?.borrowerFirstName).toBeNull();
    expect(item?.borrowerLastName).toBeNull();
    expect(item?.borrowedAt).toBeNull();
    expect(item?.lastReturnedAt).toBeTruthy();
  });
});
