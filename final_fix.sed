# В showCallHistory исправляем result.NextCallDate
s/result\.NextCallDate\.IsZero()/!result\.NextCallDate\.Valid || result\.NextCallDate\.Time\.IsZero()/g
s/result\.NextCallDate\.Format(\"02\.01\.2006\")/result\.NextCallDate\.Time\.Format(\"02\.01\.2006\")/g
