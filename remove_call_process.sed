# Удаляем обработку StepCallResult
/case models\.StepCallResult:/,/return nil/d

# Удаляем обработку StepCallNotes  
/case models\.StepCallNotes:/,/return nil/d

# Удаляем обработку StepSetNextCall
/case models\.StepSetNextCall:/,/return h\.completeCall/d
