// Keep recurring poll work from piling up while a previous poll is pending.
// Explicit refresh actions should call their refresh function directly instead.
export function createPollSingleFlight(run) {
  let inFlight = false;

  return (...args) => {
    if (inFlight) return;
    inFlight = true;
    try {
      return Promise.resolve(run(...args)).finally(() => {
        inFlight = false;
      });
    } catch (error) {
      inFlight = false;
      throw error;
    }
  };
}
