package database

// FinderInserterUpdaterRemover implements the Repository interface by delegating tasks
// to the underlying Inserter, Finder, Updater, and Remover implementations.
type FinderInserterUpdaterRemoverPostgresImpl[DomainModel any] struct {
	Finder   Finder[DomainModel]
	Inserter Inserter[DomainModel]
	Updater  Updater[DomainModel]
	Remover  Remover
}

// NewCompositeRepository instantiates the composite repository with your
// underlying implementations.
func NewFinderInserterUpdaterRemover[DomainModel any](
	finder Finder[DomainModel],
	inserter Inserter[DomainModel],
	updater Updater[DomainModel],
	remover Remover,

) FinderInserterUpdaterRemoverPostgresImpl[DomainModel] {
	return FinderInserterUpdaterRemoverPostgresImpl[DomainModel]{
		Finder:   finder,
		Inserter: inserter,
		Updater:  updater,
		Remover:  remover,
	}
}
