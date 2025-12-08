# В showMachinesList исправляем NextCallAt
s/machine.NextCallAt.IsZero()/!machine.NextCallAt.Valid || machine.NextCallAt.Time.IsZero()/g
s/machine.NextCallAt.After/FromNullTime(machine.NextCallAt).After/g
s/machine.NextCallAt.Format(\"02.01\")/machine.NextCallAt.Time.Format(\"02.01\")/g

# В showMachineDetail исправляем все использования
s/machine.NextCallAt.IsZero()/!machine.NextCallAt.Valid || machine.NextCallAt.Time.IsZero()/g
s/machine.NextCallAt.Before/FromNullTime(machine.NextCallAt).Before/g
s/machine.NextCallAt.Equal/FromNullTime(machine.NextCallAt).Equal/g
s/machine.NextCallAt.Sub/FromNullTime(machine.NextCallAt).Sub/g
s/machine.NextCallAt.Format(\"02.01.2006\")/machine.NextCallAt.Time.Format(\"02.01.2006\")/g
s/machine.LastCallAt.IsZero()/!machine.LastCallAt.Valid || machine.LastCallAt.Time.IsZero()/g
s/machine.LastCallAt.Format/machine.LastCallAt.Time.Format/g

# В showCallList исправляем
s/machine.NextCallAt.IsZero()/!machine.NextCallAt.Valid || machine.NextCallAt.Time.IsZero()/g
s/machine.LastCallAt.IsZero()/!machine.LastCallAt.Valid || machine.LastCallAt.Time.IsZero()/g
s/time.Since(machine.LastCallAt)/time.Since(FromNullTime(machine.LastCallAt))/g
